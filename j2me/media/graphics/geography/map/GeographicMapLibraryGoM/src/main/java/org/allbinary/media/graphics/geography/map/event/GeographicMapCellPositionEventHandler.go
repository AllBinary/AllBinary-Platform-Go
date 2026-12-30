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

type GeographicMapCellPositionEventHandler struct {
    BasicEventHandler
    List IBasicArrayList
}

var GeographicMapCellPositionEventHandler_Instance *GeographicMapCellPositionEventHandler 

func (this *GeographicMapCellPositionEventHandler) initFields() {
    this.List = NewBasicArrayListD()
}


func GeographicMapCellPositionEventHandler_GetInstance() *GeographicMapCellPositionEventHandler {
GeographicMapCellPositionEventHandler_EnsureInitialized()

        return (*GeographicMapCellPositionEventHandler_Instance_Access())
}


func NewGeographicMapCellPositionEventHandler() *GeographicMapCellPositionEventHandler {
javaObject := new(GeographicMapCellPositionEventHandler)
 return JavaInit_NewGeographicMapCellPositionEventHandler(javaObject, javaObject) }
func JavaInit_NewGeographicMapCellPositionEventHandler(this *GeographicMapCellPositionEventHandler, javaSelf any) *GeographicMapCellPositionEventHandler {
GeographicMapCellPositionEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *GeographicMapCellPositionEventHandler) AddListener(miniMapLayer IMiniMapLayer) {
miniMapLayer = JavaDesktopDynamic(miniMapLayer)

        if !this.List.Contains(miniMapLayer) {
            this.List.Add(miniMapLayer)
        }
}


func (this *GeographicMapCellPositionEventHandler) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *GeographicMapCellPositionEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *GeographicMapCellPositionEventHandler) FireEvent(eventObject IAllBinaryEventObject) {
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
                var miniMapLayer IMiniMapLayer = func() IMiniMapLayer { value := any(this.List.Get(index)); if value == nil { var zero IMiniMapLayer; return zero }; return value.(IMiniMapLayer) }(); _ = miniMapLayer
                miniMapLayer.OnGeographicMapCellPositionEvent(func() *GeographicMapCellPositionEvent { value := any(eventObject); if value == nil { var zero *GeographicMapCellPositionEvent; return zero }; return value.(*GeographicMapCellPositionEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
func (this *GeographicMapCellPositionEventHandler) FireRemoveEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

        { // synchronized (this.LockObject)
            var list IBasicArrayList = this.EventListenerInterfaceList; _ = list
            for index := int(this.List.Size()); Java_PreDecrement(&index) >= 0;  {
                if tryControl1 := func() (tryControl1 int) {
                    defer func() {
                        if recovered := recover(); recovered != nil {
                            e := Java_ToError(recovered)
                            _ = e
                    this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, EventStrings_GetInstance().FIRE_EVENT, e)
                        }
                    }()
                    var miniMapLayer IMiniMapLayer = func() IMiniMapLayer { value := any(this.List.Get(index)); if value == nil { var zero IMiniMapLayer; return zero }; return value.(IMiniMapLayer) }(); _ = miniMapLayer
                    miniMapLayer.OnRemoveGeographicMapCellPositionEvent(func() *GeographicMapCellPositionEvent { value := any(eventObject); if value == nil { var zero *GeographicMapCellPositionEvent; return zero }; return value.(*GeographicMapCellPositionEvent) }())
                    return
                }(); tryControl1 == 1 {
                    return
                }
            }
            var eventListenerInterface EventListenerInterface; _ = eventListenerInterface
            var geographicMapCellPositionEventListenerInterface GeographicMapCellPositionEventListenerInterface; _ = geographicMapCellPositionEventListenerInterface
            var size int = list.Size(); _ = size
            for index := int(0); index < size; index++ {
                if tryControl1 := func() (tryControl1 int) {
                    defer func() {
                        if recovered := recover(); recovered != nil {
                            e := Java_ToError(recovered)
                            _ = e
                    this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, EventStrings_GetInstance().FIRE_EVENT, e)
                        }
                    }()
                    eventListenerInterface = func() EventListenerInterface { value := any(list.Get(index)); if value == nil { var zero EventListenerInterface; return zero }; return value.(EventListenerInterface) }()
                    geographicMapCellPositionEventListenerInterface = (func() GeographicMapCellPositionEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero GeographicMapCellPositionEventListenerInterface; return zero }; return value.(GeographicMapCellPositionEventListenerInterface) }())
                    geographicMapCellPositionEventListenerInterface.OnRemoveGeographicMapCellPositionEvent(func() *GeographicMapCellPositionEvent { value := any(eventObject); if value == nil { var zero *GeographicMapCellPositionEvent; return zero }; return value.(*GeographicMapCellPositionEvent) }())
                    return
                }(); tryControl1 == 1 {
                    return
                }
            }
        }
}


// throws Exception
func (this *GeographicMapCellPositionEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var geographicMapCellPositionEventListenerInterface GeographicMapCellPositionEventListenerInterface = (func() GeographicMapCellPositionEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero GeographicMapCellPositionEventListenerInterface; return zero }; return value.(GeographicMapCellPositionEventListenerInterface) }()); _ = geographicMapCellPositionEventListenerInterface
        geographicMapCellPositionEventListenerInterface.OnGeographicMapCellPositionEvent(func() *GeographicMapCellPositionEvent { value := any(eventObject); if value == nil { var zero *GeographicMapCellPositionEvent; return zero }; return value.(*GeographicMapCellPositionEvent) }())
}

var GeographicMapCellPositionEventHandler_classInit JavaClassInit
func GeographicMapCellPositionEventHandler_EnsureInitialized() {
GeographicMapCellPositionEventHandler_classInit.Ensure(func() {
GeographicMapCellPositionEventHandler_Instance = NewGeographicMapCellPositionEventHandler()
})
}
func GeographicMapCellPositionEventHandler_Instance_Access() **GeographicMapCellPositionEventHandler { GeographicMapCellPositionEventHandler_EnsureInitialized(); return &GeographicMapCellPositionEventHandler_Instance }
