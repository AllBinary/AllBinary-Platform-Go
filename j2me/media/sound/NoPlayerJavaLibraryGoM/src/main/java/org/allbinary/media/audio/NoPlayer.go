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

type NoPlayer struct {
    BasicPlayer
}

var NoPlayer_NO_PLAYER *NoPlayer 


func NewNoPlayer() *NoPlayer {
javaObject := new(NoPlayer)
 return JavaInit_NewNoPlayer(javaObject, javaObject) }
func JavaInit_NewNoPlayer(this *NoPlayer, javaSelf any) *NoPlayer {
NoPlayer_EnsureInitialized()

    
    JavaInit_NewBasicPlayer(&this.BasicPlayer, javaSelf)
    return this
}


func (this *NoPlayer) Close() {
}


func (this *NoPlayer) GetContentType() string {
        return StringUtil_GetInstance().NULL_STRING
}


func (this *NoPlayer) GetControl(controlType string) Control {
        return NewNullControl()
}


func (this *NoPlayer) GetControls() []Control {
        return make([]Control, 0)
}


var NoPlayer_classInit JavaClassInit
func NoPlayer_EnsureInitialized() {
NoPlayer_classInit.Ensure(func() {
NoPlayer_NO_PLAYER = NewNoPlayer()
})
}
func NoPlayer_NO_PLAYER_Access() **NoPlayer { NoPlayer_EnsureInitialized(); return &NoPlayer_NO_PLAYER }
