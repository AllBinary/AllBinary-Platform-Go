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

type GameAdState struct {
    GameAdStateBase
}

// Implements VirtualKeyboardEventListenerInterface



func NewGameAdState(adConfiguration IAdConfiguration) *GameAdState {
adConfiguration = JavaDesktopDynamic(adConfiguration)

javaObject := new(GameAdState)
 return JavaInit_NewGameAdState(javaObject, javaObject, adConfiguration) }
func JavaInit_NewGameAdState(this *GameAdState, javaSelf any, adConfiguration IAdConfiguration) *GameAdState {
adConfiguration = JavaDesktopDynamic(adConfiguration)

    
        JavaInit_NewGameAdStateBase(&this.GameAdStateBase, javaSelf, adConfiguration)
        VirtualKeyboardEventHandler_GetInstance().AddListenerInterface(this)
    return this
}


// throws Exception
func (this *GameAdState) OnVirtualKeyboardEvent(virtualKeyboardEvent *VirtualKeyboardEvent) {
}


func (this *GameAdState) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

        this.GameAdStateBase.OnEvent(eventObject)
}
