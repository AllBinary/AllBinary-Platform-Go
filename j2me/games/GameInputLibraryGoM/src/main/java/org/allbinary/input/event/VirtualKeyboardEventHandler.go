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

type VirtualKeyboardEventHandler struct {
    BasicEventHandler
    SHOW_EVENT *VirtualKeyboardEvent
    HIDE_EVENT *VirtualKeyboardEvent
}

var VirtualKeyboardEventHandler_GameKeyEventHandler *VirtualKeyboardEventHandler 

func (this *VirtualKeyboardEventHandler) initFields() {
    this.SHOW_EVENT = NewVirtualKeyboardEvent(BooleanFactory_GetInstance().TRUE)
    this.HIDE_EVENT = NewVirtualKeyboardEvent(BooleanFactory_GetInstance().FALSE)
}


func NewVirtualKeyboardEventHandler() *VirtualKeyboardEventHandler {
javaObject := new(VirtualKeyboardEventHandler)
 return JavaInit_NewVirtualKeyboardEventHandler(javaObject, javaObject) }
func JavaInit_NewVirtualKeyboardEventHandler(this *VirtualKeyboardEventHandler, javaSelf any) *VirtualKeyboardEventHandler {
VirtualKeyboardEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func VirtualKeyboardEventHandler_GetInstance() *VirtualKeyboardEventHandler {
VirtualKeyboardEventHandler_EnsureInitialized()

        return (*VirtualKeyboardEventHandler_GameKeyEventHandler_Access())
}


// throws Exception
func (this *VirtualKeyboardEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var virtualKeyboardEventListenerInterface VirtualKeyboardEventListenerInterface = func() VirtualKeyboardEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero VirtualKeyboardEventListenerInterface; return zero }; return value.(VirtualKeyboardEventListenerInterface) }(); _ = virtualKeyboardEventListenerInterface
        virtualKeyboardEventListenerInterface.OnVirtualKeyboardEvent(func() *VirtualKeyboardEvent { value := any(eventObject); if value == nil { var zero *VirtualKeyboardEvent; return zero }; return value.(*VirtualKeyboardEvent) }())
}


func (this *VirtualKeyboardEventHandler) Open() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "open", e)
                }
            }()
            time.Sleep(time.Duration(120) * time.Millisecond)
            JavaDesktopDynamic[IBasicEventHandler](this).FireEvent(this.SHOW_EVENT)
            return
        }(); tryControl1 == 1 {
            return
        }
}


// throws Exception
func (this *VirtualKeyboardEventHandler) Close() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.CLOSE, e)
                }
            }()
            time.Sleep(time.Duration(120) * time.Millisecond)
            JavaDesktopDynamic[IBasicEventHandler](this).FireEvent(this.HIDE_EVENT)
            return
        }(); tryControl1 == 1 {
            return
        }
}


var VirtualKeyboardEventHandler_classInit JavaClassInit
func VirtualKeyboardEventHandler_EnsureInitialized() {
VirtualKeyboardEventHandler_classInit.Ensure(func() {
VirtualKeyboardEventHandler_GameKeyEventHandler = NewVirtualKeyboardEventHandler()
})
}
func VirtualKeyboardEventHandler_GameKeyEventHandler_Access() **VirtualKeyboardEventHandler { VirtualKeyboardEventHandler_EnsureInitialized(); return &VirtualKeyboardEventHandler_GameKeyEventHandler }
