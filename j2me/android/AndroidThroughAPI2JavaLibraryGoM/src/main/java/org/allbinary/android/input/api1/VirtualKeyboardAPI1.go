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

type VirtualKeyboardAPI1 struct {
    VirtualKeyboard
}

// Implements VirtualKeyboardEventListenerInterface

var VirtualKeyboardAPI1_MIN_API int = 1
var VirtualKeyboardAPI1_MAX_API int = 2


func NewVirtualKeyboardAPI1(activity *Activity) *VirtualKeyboardAPI1 {
    this := &VirtualKeyboardAPI1{}
    this.VirtualKeyboard = *NewVirtualKeyboard()
    return this
}


func (this *VirtualKeyboardAPI1) OnVirtualKeyboardEvent(virtualKeyboardEvent *VirtualKeyboardEvent) {
        this.VirtualKeyboard.OnVirtualKeyboardEvent(virtualKeyboardEvent)
}


func (this *VirtualKeyboardAPI1) OnEvent(eventObject IAllBinaryEventObject) {
        this.VirtualKeyboard.OnEvent(eventObject)
}

