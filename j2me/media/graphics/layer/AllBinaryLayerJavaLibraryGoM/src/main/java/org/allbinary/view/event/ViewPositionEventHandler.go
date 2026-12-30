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

type ViewPositionEventHandler struct {
    BasicEventHandler
    List IBasicArrayList
}

var ViewPositionEventHandler_SINGLETON *ViewPositionEventHandler 

func (this *ViewPositionEventHandler) initFields() {
    this.List = NewBasicArrayListD()
}


func ViewPositionEventHandler_GetInstance() *ViewPositionEventHandler {
ViewPositionEventHandler_EnsureInitialized()

        return (*ViewPositionEventHandler_SINGLETON_Access())
}


func NewViewPositionEventHandler() *ViewPositionEventHandler {
javaObject := new(ViewPositionEventHandler)
 return JavaInit_NewViewPositionEventHandler(javaObject, javaObject) }
func JavaInit_NewViewPositionEventHandler(this *ViewPositionEventHandler, javaSelf any) *ViewPositionEventHandler {
ViewPositionEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *ViewPositionEventHandler) AddListener(layerInterface IAllBinaryLayer) {
layerInterface = JavaDesktopDynamic(layerInterface)

        if !this.List.Contains(layerInterface) {
            this.List.Add(layerInterface)
        }
}


func (this *ViewPositionEventHandler) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *ViewPositionEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *ViewPositionEventHandler) FireEvent(eventObject IAllBinaryEventObject) {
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
                var layerInterface IAllBinaryLayer = func() IAllBinaryLayer { value := any(this.List.BasicArrayList_().ObjectArray[index]); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }(); _ = layerInterface
                layerInterface.OnChangeEvent(func() *ViewPositionEvent { value := any(eventObject); if value == nil { var zero *ViewPositionEvent; return zero }; return value.(*ViewPositionEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
func (this *ViewPositionEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var viewPositionEventListenerInterface ViewPositionEventListenerInterface = (func() ViewPositionEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero ViewPositionEventListenerInterface; return zero }; return value.(ViewPositionEventListenerInterface) }()); _ = viewPositionEventListenerInterface
        viewPositionEventListenerInterface.OnChangeEvent(func() *ViewPositionEvent { value := any(eventObject); if value == nil { var zero *ViewPositionEvent; return zero }; return value.(*ViewPositionEvent) }())
}


var ViewPositionEventHandler_classInit JavaClassInit
func ViewPositionEventHandler_EnsureInitialized() {
ViewPositionEventHandler_classInit.Ensure(func() {
ViewPositionEventHandler_SINGLETON = NewViewPositionEventHandler()
})
}
func ViewPositionEventHandler_SINGLETON_Access() **ViewPositionEventHandler { ViewPositionEventHandler_EnsureInitialized(); return &ViewPositionEventHandler_SINGLETON }
