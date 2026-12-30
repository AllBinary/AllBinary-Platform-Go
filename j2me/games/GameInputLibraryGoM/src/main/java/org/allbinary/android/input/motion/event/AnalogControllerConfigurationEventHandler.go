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

type AnalogControllerConfigurationEventHandler struct {
    BasicEventHandler
    List IBasicArrayList
}

var AnalogControllerConfigurationEventHandler_Instance *AnalogControllerConfigurationEventHandler 

func (this *AnalogControllerConfigurationEventHandler) initFields() {
    this.List = NewBasicArrayListD()
}


func AnalogControllerConfigurationEventHandler_GetInstance() *AnalogControllerConfigurationEventHandler {
AnalogControllerConfigurationEventHandler_EnsureInitialized()

        return (*AnalogControllerConfigurationEventHandler_Instance_Access())
}


func NewAnalogControllerConfigurationEventHandler() *AnalogControllerConfigurationEventHandler {
javaObject := new(AnalogControllerConfigurationEventHandler)
 return JavaInit_NewAnalogControllerConfigurationEventHandler(javaObject, javaObject) }
func JavaInit_NewAnalogControllerConfigurationEventHandler(this *AnalogControllerConfigurationEventHandler, javaSelf any) *AnalogControllerConfigurationEventHandler {
AnalogControllerConfigurationEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *AnalogControllerConfigurationEventHandler) AddListener(analogControllerConfigurationEventListenerInterface AnalogControllerConfigurationEventListenerInterface) {
analogControllerConfigurationEventListenerInterface = JavaDesktopDynamic(analogControllerConfigurationEventListenerInterface)

        if !this.List.Contains(analogControllerConfigurationEventListenerInterface) {
            this.List.Add(analogControllerConfigurationEventListenerInterface)
        }
}


func (this *AnalogControllerConfigurationEventHandler) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *AnalogControllerConfigurationEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *AnalogControllerConfigurationEventHandler) FireEvent(eventObject IAllBinaryEventObject) {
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
                var playerGameInput AnalogControllerConfigurationEventListenerInterface = func() AnalogControllerConfigurationEventListenerInterface { value := any(this.List.BasicArrayList_().ObjectArray[index]); if value == nil { var zero AnalogControllerConfigurationEventListenerInterface; return zero }; return value.(AnalogControllerConfigurationEventListenerInterface) }(); _ = playerGameInput
                playerGameInput.OnAnalogControllerConfigurationEvent(func() *AnalogControllerConfigurationEvent { value := any(eventObject); if value == nil { var zero *AnalogControllerConfigurationEvent; return zero }; return value.(*AnalogControllerConfigurationEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
func (this *AnalogControllerConfigurationEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var analogControllerConfigurationEventListenerInterface AnalogControllerConfigurationEventListenerInterface = (func() AnalogControllerConfigurationEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero AnalogControllerConfigurationEventListenerInterface; return zero }; return value.(AnalogControllerConfigurationEventListenerInterface) }()); _ = analogControllerConfigurationEventListenerInterface
        analogControllerConfigurationEventListenerInterface.OnAnalogControllerConfigurationEvent(func() *AnalogControllerConfigurationEvent { value := any(eventObject); if value == nil { var zero *AnalogControllerConfigurationEvent; return zero }; return value.(*AnalogControllerConfigurationEvent) }())
}


var AnalogControllerConfigurationEventHandler_classInit JavaClassInit
func AnalogControllerConfigurationEventHandler_EnsureInitialized() {
AnalogControllerConfigurationEventHandler_classInit.Ensure(func() {
AnalogControllerConfigurationEventHandler_Instance = NewAnalogControllerConfigurationEventHandler()
})
}
func AnalogControllerConfigurationEventHandler_Instance_Access() **AnalogControllerConfigurationEventHandler { AnalogControllerConfigurationEventHandler_EnsureInitialized(); return &AnalogControllerConfigurationEventHandler_Instance }
