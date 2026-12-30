/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type GameKey struct {
    Input
}

var GameKey_NULL_GAME_KEY *GameKey 


func NewGameKey(key int, name string) *GameKey {
javaObject := new(GameKey)
 return JavaInit_NewGameKey(javaObject, javaObject, key, name) }
func JavaInit_NewGameKey(this *GameKey, javaSelf any, key int, name string) *GameKey {
GameKey_EnsureInitialized()

    
        JavaInit_NewInput(&this.Input, javaSelf, key, name)
    return this
}


func (this *GameKey) ToString() string {
        return JavaDesktopString(NewStringMaker().Append("GameKey ").Append(this.Input.ToString()))
}

func (this *GameKey) String() string {
    return this.ToString()
}


var GameKey_classInit JavaClassInit
func GameKey_EnsureInitialized() {
GameKey_classInit.Ensure(func() {
GameKey_NULL_GAME_KEY = NewGameKey(-1, StringUtil_GetInstance().NULL_STRING)
})
}
func GameKey_NULL_GAME_KEY_Access() **GameKey { GameKey_EnsureInitialized(); return &GameKey_NULL_GAME_KEY }
