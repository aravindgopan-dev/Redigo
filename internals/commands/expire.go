package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
	"strconv"
	"time"
)

func Expire(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if err := CheckAuth(appState, userState); err != nil {
		return err
	}
	if queued := CheckTransaction(userState, v); queued != nil {
		return queued
	}

	if len(v.Array) != 3 {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR wrong number of arguments for 'expire' command",
		}
	}

	appState.DB.Mutex.Lock()
	defer appState.DB.Mutex.Unlock()

	key := v.Array[1].Bulk
	secondsStr := v.Array[2].Bulk

	seconds, err := strconv.ParseInt(secondsStr, 10, 64)
	if err != nil {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR value is not an integer or out of range",
		}
	}

	val, exists := appState.DB.Hashtable[key]
	if !exists {
		return &protocol.Value{
			Typ: protocol.INTEGER,
			Num: 0,
		}
	}

	val.TTL = time.Now().Add(time.Duration(seconds) * time.Second)

	return &protocol.Value{
		Typ: protocol.INTEGER,
		Num: 1,
	}
}
