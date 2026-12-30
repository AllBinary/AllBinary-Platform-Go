/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type NullEmulatorView struct {
}

// Implements EmulatorViewInterface

var NullEmulatorView_NULL_EMULATOR_VIEW *NullEmulatorView 

func NewNullEmulatorView() *NullEmulatorView {
javaObject := new(NullEmulatorView)
 return JavaInit_NewNullEmulatorView(javaObject, javaObject) }
func JavaInit_NewNullEmulatorView(this *NullEmulatorView, javaSelf any) *NullEmulatorView {
NullEmulatorView_EnsureInitialized()

    
    return this
}


func (this *NullEmulatorView) SetMidlet(midlet IMIDlet) {
midlet = JavaDesktopDynamic(midlet)

}


func (this *NullEmulatorView) OnEmulatorInitComplete(midletActivity any) {
}


func (this *NullEmulatorView) OnSetDisplayable(displayable IDisplayable) {
displayable = JavaDesktopDynamic(displayable)

}


var NullEmulatorView_classInit JavaClassInit
func NullEmulatorView_EnsureInitialized() {
NullEmulatorView_classInit.Ensure(func() {
NullEmulatorView_NULL_EMULATOR_VIEW = NewNullEmulatorView()
})
}
func NullEmulatorView_NULL_EMULATOR_VIEW_Access() **NullEmulatorView { NullEmulatorView_EnsureInitialized(); return &NullEmulatorView_NULL_EMULATOR_VIEW }
