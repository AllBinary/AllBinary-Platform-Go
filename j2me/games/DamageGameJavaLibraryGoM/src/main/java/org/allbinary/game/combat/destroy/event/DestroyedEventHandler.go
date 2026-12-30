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

type DestroyedEventHandler struct {
    BasicEventHandler
    List IBasicArrayList
}

var DestroyedEventHandler_CLASS_LOCK_OBJECT *SynchObject 
var DestroyedEventHandler_Instance *DestroyedEventHandler 

func (this *DestroyedEventHandler) initFields() {
    this.List = NewBasicArrayListD()
}


func DestroyedEventHandler_GetInstance() *DestroyedEventHandler {
DestroyedEventHandler_EnsureInitialized()

        { // synchronized (DestroyedEventHandler_CLASS_LOCK_OBJECT)
            return (*DestroyedEventHandler_Instance_Access())
        }
    panic("unreachable")
}


func NewDestroyedEventHandler() *DestroyedEventHandler {
javaObject := new(DestroyedEventHandler)
 return JavaInit_NewDestroyedEventHandler(javaObject, javaObject) }
func JavaInit_NewDestroyedEventHandler(this *DestroyedEventHandler, javaSelf any) *DestroyedEventHandler {
DestroyedEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *DestroyedEventHandler) AddListener(collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer) {
collidableDestroyableDamageableLayer = JavaDesktopDynamic(collidableDestroyableDamageableLayer)

        if !this.List.Contains(collidableDestroyableDamageableLayer) {
            this.List.Add(collidableDestroyableDamageableLayer)
        }
}


func (this *DestroyedEventHandler) RemoveAllListeners() {
        { // synchronized (this.LockObject)
            this.List.Clear()
            this.BasicEventHandler.RemoveAllListeners()
        }
}


func (this *DestroyedEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        { // synchronized (this.LockObject)
            this.List.Remove(eventListenerInterface)
            this.BasicEventHandler.RemoveListener(eventListenerInterface)
        }
}


// throws Exception
func (this *DestroyedEventHandler) FireEvent(eventObject IAllBinaryEventObject) {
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
                var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(this.List.BasicArrayList_().ObjectArray[index]); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = collidableDestroyableDamageableLayer
                collidableDestroyableDamageableLayer.OnDestroyed(func() *DestroyedEvent { value := any(eventObject); if value == nil { var zero *DestroyedEvent; return zero }; return value.(*DestroyedEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
func (this *DestroyedEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var destroyedEventListenerInterface DestroyedEventListenerInterface = func() DestroyedEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero DestroyedEventListenerInterface; return zero }; return value.(DestroyedEventListenerInterface) }(); _ = destroyedEventListenerInterface
        destroyedEventListenerInterface.OnDestroyed(func() *DestroyedEvent { value := any(eventObject); if value == nil { var zero *DestroyedEvent; return zero }; return value.(*DestroyedEvent) }())
}

var DestroyedEventHandler_classInit JavaClassInit
func DestroyedEventHandler_EnsureInitialized() {
DestroyedEventHandler_classInit.Ensure(func() {
DestroyedEventHandler_CLASS_LOCK_OBJECT = NewSynchObject()
DestroyedEventHandler_Instance = NewDestroyedEventHandler()
})
}
func DestroyedEventHandler_CLASS_LOCK_OBJECT_Access() **SynchObject { DestroyedEventHandler_EnsureInitialized(); return &DestroyedEventHandler_CLASS_LOCK_OBJECT }
func DestroyedEventHandler_Instance_Access() **DestroyedEventHandler { DestroyedEventHandler_EnsureInitialized(); return &DestroyedEventHandler_Instance }
