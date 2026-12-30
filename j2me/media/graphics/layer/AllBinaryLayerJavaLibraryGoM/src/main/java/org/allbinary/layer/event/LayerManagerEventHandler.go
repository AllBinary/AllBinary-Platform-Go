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

type LayerManagerEventHandler struct {
    BasicEventHandler
    List IBasicArrayList
    CREATE string
    DELETE string
}

var LayerManagerEventHandler_Instance *LayerManagerEventHandler 

func (this *LayerManagerEventHandler) initFields() {
    this.List = NewBasicArrayListD()
    this.CREATE = "Create"
    this.DELETE = "Delete"
}


func LayerManagerEventHandler_GetInstance() *LayerManagerEventHandler {
LayerManagerEventHandler_EnsureInitialized()

        return (*LayerManagerEventHandler_Instance_Access())
}


func NewLayerManagerEventHandler() *LayerManagerEventHandler {
javaObject := new(LayerManagerEventHandler)
 return JavaInit_NewLayerManagerEventHandler(javaObject, javaObject) }
func JavaInit_NewLayerManagerEventHandler(this *LayerManagerEventHandler, javaSelf any) *LayerManagerEventHandler {
LayerManagerEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *LayerManagerEventHandler) AddListener(layerManagerEventListener ILayerManagerEventListener) {
layerManagerEventListener = JavaDesktopDynamic(layerManagerEventListener)

        if !this.List.Contains(layerManagerEventListener) {
            this.List.Add(layerManagerEventListener)
        }
}


func (this *LayerManagerEventHandler) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *LayerManagerEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *LayerManagerEventHandler) FireEvent(eventObject IAllBinaryEventObject) {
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
                var layerManagerEventListener ILayerManagerEventListener = func() ILayerManagerEventListener { value := any(this.List.BasicArrayList_().ObjectArray[index]); if value == nil { var zero ILayerManagerEventListener; return zero }; return value.(ILayerManagerEventListener) }(); _ = layerManagerEventListener
                layerManagerEventListener.OnCreateLayerManagerEvent(func() *LayerManagerEvent { value := any(eventObject); if value == nil { var zero *LayerManagerEvent; return zero }; return value.(*LayerManagerEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
// synchronized
func (this *LayerManagerEventHandler) FireDeleteEvent(eventObject IAllBinaryEventObject) {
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
                var layerManagerEventListener ILayerManagerEventListener = func() ILayerManagerEventListener { value := any(this.List.BasicArrayList_().ObjectArray[index]); if value == nil { var zero ILayerManagerEventListener; return zero }; return value.(ILayerManagerEventListener) }(); _ = layerManagerEventListener
                layerManagerEventListener.OnDeleteLayerManagerEvent(func() *LayerManagerEvent { value := any(eventObject); if value == nil { var zero *LayerManagerEvent; return zero }; return value.(*LayerManagerEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        var eventListenerInterfaceList IBasicArrayList = this.EventListenerInterfaceList; _ = eventListenerInterfaceList
        var eventListenerInterface EventListenerInterface; _ = eventListenerInterface
        var layerManagerEventListenerInterface LayerManagerEventListenerInterface; _ = layerManagerEventListenerInterface
        var listenerIndex int = 0; _ = listenerIndex
        for listenerIndex < eventListenerInterfaceList.Size() {
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, EventStrings_GetInstance().FIRE_EVENT, e)
                    }
                }()
                eventListenerInterface = func() EventListenerInterface { value := any(eventListenerInterfaceList.BasicArrayList_().ObjectArray[listenerIndex]); if value == nil { var zero EventListenerInterface; return zero }; return value.(EventListenerInterface) }()
                layerManagerEventListenerInterface = (func() LayerManagerEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero LayerManagerEventListenerInterface; return zero }; return value.(LayerManagerEventListenerInterface) }())
                layerManagerEventListenerInterface.OnDeleteLayerManagerEvent(func() *LayerManagerEvent { value := any(eventObject); if value == nil { var zero *LayerManagerEvent; return zero }; return value.(*LayerManagerEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
            listenerIndex++
        }
}


// throws Exception
func (this *LayerManagerEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var layerManagerEventListenerInterface LayerManagerEventListenerInterface = (func() LayerManagerEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero LayerManagerEventListenerInterface; return zero }; return value.(LayerManagerEventListenerInterface) }()); _ = layerManagerEventListenerInterface
        layerManagerEventListenerInterface.OnCreateLayerManagerEvent(func() *LayerManagerEvent { value := any(eventObject); if value == nil { var zero *LayerManagerEvent; return zero }; return value.(*LayerManagerEvent) }())
}


var LayerManagerEventHandler_classInit JavaClassInit
func LayerManagerEventHandler_EnsureInitialized() {
LayerManagerEventHandler_classInit.Ensure(func() {
LayerManagerEventHandler_Instance = NewLayerManagerEventHandler()
})
}
func LayerManagerEventHandler_Instance_Access() **LayerManagerEventHandler { LayerManagerEventHandler_EnsureInitialized(); return &LayerManagerEventHandler_Instance }
