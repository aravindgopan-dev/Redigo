package commands

import (
	"path"
	"redis/internals/protocol"
	"redis/internals/state"
)

// Keys returns all keys matching the given pattern
// Uses path.Match for glob-style pattern matching
func Keys(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if err := CheckAuth(appState, userState); err != nil {
		return err
	}
	if queued := CheckTransaction(userState, v); queued != nil {
		return queued
	}

	if len(v.Array) != 2 {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR wrong number of arguments for 'keys' command",
		}
	}

	appState.DB.Mutex.Lock()
	defer appState.DB.Mutex.Unlock()

	pattern := v.Array[1].Bulk
	matchingKeys := []protocol.Value{}

	for key := range appState.DB.Hashtable {
		if deleteIfExpired(key, appState) {
			continue
		}

		matched, err := path.Match(pattern, key)
		if err != nil {
			return &protocol.Value{
				Typ: protocol.ERROR,
				Err: "ERR invalid pattern: " + err.Error(),
			}
		}
		if matched {
			matchingKeys = append(matchingKeys, protocol.Value{
				Typ:  protocol.BULK,
				Bulk: key,
			})
		}
	}

	return &protocol.Value{
		Typ:   protocol.ARRAY,
		Array: matchingKeys,
	}
}
