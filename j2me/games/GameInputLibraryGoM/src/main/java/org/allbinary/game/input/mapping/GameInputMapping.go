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

type GameInputMapping struct {
    Name string
    GameKey *GameKey
}


func (this *GameInputMapping) initFields() {
    this.Name = StringUtil_GetInstance().EMPTY_STRING
    this.GameKey = (*GameKey_NULL_GAME_KEY_Access())
}


func NewGameInputMapping(name string, gameKey *GameKey) *GameInputMapping {
javaObject := new(GameInputMapping)
 return JavaInit_NewGameInputMapping(javaObject, javaObject, name, gameKey) }
func JavaInit_NewGameInputMapping(this *GameInputMapping, javaSelf any, name string, gameKey *GameKey) *GameInputMapping {
    
    this.initFields()
        this.SetName(name)
        this.SetGameKey(gameKey)
    return this
}


func (this *GameInputMapping) SetGameKey(gameKey *GameKey) {
        this.GameKey = gameKey
}


func (this *GameInputMapping) GetGameKey() *GameKey {
        return this.GameKey
}


func (this *GameInputMapping) SetName(name string) {
        this.Name = name
}


func (this *GameInputMapping) GetName() string {
        return this.Name
}

