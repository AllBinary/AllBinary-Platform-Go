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

type DestroyEventCircularStaticPool struct {
    EVENT_POOL *AllBinaryEventCircularPool
}

var DestroyEventCircularStaticPool_Instance *DestroyEventCircularStaticPool 

func (this *DestroyEventCircularStaticPool) initFields() {
    this.EVENT_POOL = NewAllBinaryEventCircularPool(20)
}


func DestroyEventCircularStaticPool_GetInstance() *DestroyEventCircularStaticPool {
DestroyEventCircularStaticPool_EnsureInitialized()

        return (*DestroyEventCircularStaticPool_Instance_Access())
}


func NewDestroyEventCircularStaticPool() *DestroyEventCircularStaticPool {
javaObject := new(DestroyEventCircularStaticPool)
 return JavaInit_NewDestroyEventCircularStaticPool(javaObject, javaObject) }
func JavaInit_NewDestroyEventCircularStaticPool(this *DestroyEventCircularStaticPool, javaSelf any) *DestroyEventCircularStaticPool {
DestroyEventCircularStaticPool_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *DestroyEventCircularStaticPool) Init(combatGameCanvas IAllBinaryGameCanvas) {
combatGameCanvas = JavaDesktopDynamic(combatGameCanvas)

        this.EVENT_POOL.InitAllBinaryEventCircularPool(NewDestroyEventFactory(combatGameCanvas))
}


// throws Exception
func (this *DestroyEventCircularStaticPool) GetInstanceForLayer(layerInterface IAllBinaryLayer) *DestroyedEvent {
layerInterface = JavaDesktopDynamic(layerInterface)

        var destroyedEvent *DestroyedEvent = func() *DestroyedEvent { value := any(this.EVENT_POOL.GetNextInstance()); if value == nil { var zero *DestroyedEvent; return zero }; return value.(*DestroyedEvent) }(); _ = destroyedEvent
        destroyedEvent.SetLayerInterfaceForCircularStaticPool(layerInterface)
        return destroyedEvent
}

var DestroyEventCircularStaticPool_classInit JavaClassInit
func DestroyEventCircularStaticPool_EnsureInitialized() {
DestroyEventCircularStaticPool_classInit.Ensure(func() {
DestroyEventCircularStaticPool_Instance = NewDestroyEventCircularStaticPool()
})
}
func DestroyEventCircularStaticPool_Instance_Access() **DestroyEventCircularStaticPool { DestroyEventCircularStaticPool_EnsureInitialized(); return &DestroyEventCircularStaticPool_Instance }
