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

type TrackingEventCircularStaticPool struct {
    LockObject *SynchObject
    EVENT_POOL *AllBinaryEventCircularPool
}

var TrackingEventCircularStaticPool_Instance *TrackingEventCircularStaticPool 

func (this *TrackingEventCircularStaticPool) initFields() {
    this.LockObject = NewSynchObject()
    this.EVENT_POOL = NewAllBinaryEventCircularPool(20)
}

func NewTrackingEventCircularStaticPool() *TrackingEventCircularStaticPool {
javaObject := new(TrackingEventCircularStaticPool)
 return JavaInit_NewTrackingEventCircularStaticPool(javaObject, javaObject) }
func JavaInit_NewTrackingEventCircularStaticPool(this *TrackingEventCircularStaticPool, javaSelf any) *TrackingEventCircularStaticPool {
TrackingEventCircularStaticPool_EnsureInitialized()

    
    this.initFields()
    return this
}


func TrackingEventCircularStaticPool_GetInstance() *TrackingEventCircularStaticPool {
TrackingEventCircularStaticPool_EnsureInitialized()

        return (*TrackingEventCircularStaticPool_Instance_Access())
}


func (this *TrackingEventCircularStaticPool) Init() {
        this.EVENT_POOL.InitAllBinaryEventCircularPool(NewTrackingEventFactory())
}


// throws Exception
func (this *TrackingEventCircularStaticPool) GetNextInstance(layerInterface IAllBinaryLayer) *TrackingEvent {
layerInterface = JavaDesktopDynamic(layerInterface)

        { // synchronized (this.LockObject)
            var trackingEvent *TrackingEvent = func() *TrackingEvent { value := any(this.EVENT_POOL.GetNextInstance()); if value == nil { var zero *TrackingEvent; return zero }; return value.(*TrackingEvent) }(); _ = trackingEvent
            trackingEvent.SetLayerInterfaceForCircularStaticPool(layerInterface)
            return trackingEvent
        }
    panic("unreachable")
}

var TrackingEventCircularStaticPool_classInit JavaClassInit
func TrackingEventCircularStaticPool_EnsureInitialized() {
TrackingEventCircularStaticPool_classInit.Ensure(func() {
TrackingEventCircularStaticPool_Instance = NewTrackingEventCircularStaticPool()
})
}
func TrackingEventCircularStaticPool_Instance_Access() **TrackingEventCircularStaticPool { TrackingEventCircularStaticPool_EnsureInitialized(); return &TrackingEventCircularStaticPool_Instance }
