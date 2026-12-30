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

type TerrainEventHandler struct {
    BasicEventHandler
    List IBasicArrayList
}

var TerrainEventHandler_Hashtable *ABHashtable[any, any] 

func (this *TerrainEventHandler) initFields() {
    this.List = NewBasicArrayListD()
}


func TerrainEventHandler_Init() {
TerrainEventHandler_EnsureInitialized()

        (*TerrainEventHandler_Hashtable_Access()) = StdUtil_GetInstance().CreateHashtable()
}


func TerrainEventHandler_GetInstance(anyType any) *TerrainEventHandler {
TerrainEventHandler_EnsureInitialized()

        var eventHandlerCanBeNull any = (*TerrainEventHandler_Hashtable_Access()).Get(anyType); _ = eventHandlerCanBeNull
        if eventHandlerCanBeNull == nil {
            eventHandlerCanBeNull = NewTerrainEventHandler()
            (*TerrainEventHandler_Hashtable_Access()).Put(anyType, eventHandlerCanBeNull)
        }
        return func() *TerrainEventHandler { value := any(eventHandlerCanBeNull); if value == nil { var zero *TerrainEventHandler; return zero }; return value.(*TerrainEventHandler) }()
}


func NewTerrainEventHandler() *TerrainEventHandler {
javaObject := new(TerrainEventHandler)
 return JavaInit_NewTerrainEventHandler(javaObject, javaObject) }
func JavaInit_NewTerrainEventHandler(this *TerrainEventHandler, javaSelf any) *TerrainEventHandler {
TerrainEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *TerrainEventHandler) AddListener(terrainEventListener *TerrainEventListener) {
        if !this.List.Contains(terrainEventListener) {
            this.List.Add(terrainEventListener)
        }
}


func (this *TerrainEventHandler) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *TerrainEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *TerrainEventHandler) FireEvent(eventObject IAllBinaryEventObject) {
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
                var terrainEventListener *TerrainEventListener = func() *TerrainEventListener { value := any(this.List.Get(index)); if value == nil { var zero *TerrainEventListener; return zero }; return value.(*TerrainEventListener) }(); _ = terrainEventListener
                terrainEventListener.OnTerrainEvent(func() *TerrainEvent { value := any(eventObject); if value == nil { var zero *TerrainEvent; return zero }; return value.(*TerrainEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
func (this *TerrainEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var terrainEventListenerInterface TerrainEventListenerInterface = func() TerrainEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero TerrainEventListenerInterface; return zero }; return value.(TerrainEventListenerInterface) }(); _ = terrainEventListenerInterface
        terrainEventListenerInterface.OnTerrainEvent(func() *TerrainEvent { value := any(eventObject); if value == nil { var zero *TerrainEvent; return zero }; return value.(*TerrainEvent) }())
}

var TerrainEventHandler_classInit JavaClassInit
func TerrainEventHandler_EnsureInitialized() {
TerrainEventHandler_classInit.Ensure(func() {
TerrainEventHandler_Hashtable = StdUtil_GetInstance().NULL_TABLE
})
}
func TerrainEventHandler_Hashtable_Access() **ABHashtable[any, any] { TerrainEventHandler_EnsureInitialized(); return &TerrainEventHandler_Hashtable }
