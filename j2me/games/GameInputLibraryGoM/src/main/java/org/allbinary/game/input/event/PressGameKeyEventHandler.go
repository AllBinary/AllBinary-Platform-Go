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

type PressGameKeyEventHandler struct {
    BasicEventHandler
    List IBasicArrayList
}

var PressGameKeyEventHandler_Instance *PressGameKeyEventHandler 

func (this *PressGameKeyEventHandler) initFields() {
    this.List = NewBasicArrayListD()
}


func PressGameKeyEventHandler_GetInstance() *PressGameKeyEventHandler {
PressGameKeyEventHandler_EnsureInitialized()

        return (*PressGameKeyEventHandler_Instance_Access())
}


func NewPressGameKeyEventHandler() *PressGameKeyEventHandler {
javaObject := new(PressGameKeyEventHandler)
 return JavaInit_NewPressGameKeyEventHandler(javaObject, javaObject) }
func JavaInit_NewPressGameKeyEventHandler(this *PressGameKeyEventHandler, javaSelf any) *PressGameKeyEventHandler {
PressGameKeyEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *PressGameKeyEventHandler) AddListener(playerGameInput IPlayerGameInput) {
playerGameInput = JavaDesktopDynamic(playerGameInput)

        if !this.List.Contains(playerGameInput) {
            this.List.Add(playerGameInput)
        }
}


func (this *PressGameKeyEventHandler) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *PressGameKeyEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *PressGameKeyEventHandler) FireEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

        for index := int(this.List.Size()); Java_PreDecrement(&index) >= 0;  {
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, EventStrings_GetInstance().FIRE_EVENT, e)
                    }
                }()
                var playerGameInput IPlayerGameInput = func() IPlayerGameInput { value := any(this.List.BasicArrayList_().ObjectArray[index]); if value == nil { var zero IPlayerGameInput; return zero }; return value.(IPlayerGameInput) }(); _ = playerGameInput
                playerGameInput.OnPressGameKeyEvent(func() *GameKeyEvent { value := any(eventObject); if value == nil { var zero *GameKeyEvent; return zero }; return value.(*GameKeyEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
func (this *PressGameKeyEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var pressGameKeyEventListenerInterface PressGameKeyEventListenerInterface = (func() PressGameKeyEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero PressGameKeyEventListenerInterface; return zero }; return value.(PressGameKeyEventListenerInterface) }()); _ = pressGameKeyEventListenerInterface
        pressGameKeyEventListenerInterface.OnPressGameKeyEvent(func() *GameKeyEvent { value := any(eventObject); if value == nil { var zero *GameKeyEvent; return zero }; return value.(*GameKeyEvent) }())
}


var PressGameKeyEventHandler_classInit JavaClassInit
func PressGameKeyEventHandler_EnsureInitialized() {
PressGameKeyEventHandler_classInit.Ensure(func() {
PressGameKeyEventHandler_Instance = NewPressGameKeyEventHandler()
})
}
func PressGameKeyEventHandler_Instance_Access() **PressGameKeyEventHandler { PressGameKeyEventHandler_EnsureInitialized(); return &PressGameKeyEventHandler_Instance }
