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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type HealLayerCircularStaticPool struct {
    AllBinaryLayerCircularPool
}



func NewHealLayerCircularStaticPool(allbinaryLayerFactoryInterface AllBinaryLayerFactoryInterface, total int) *HealLayerCircularStaticPool {
allbinaryLayerFactoryInterface = JavaDesktopDynamic(allbinaryLayerFactoryInterface)

javaObject := new(HealLayerCircularStaticPool)
 return JavaInit_NewHealLayerCircularStaticPool(javaObject, javaObject, allbinaryLayerFactoryInterface, total) }
func JavaInit_NewHealLayerCircularStaticPool(this *HealLayerCircularStaticPool, javaSelf any, allbinaryLayerFactoryInterface AllBinaryLayerFactoryInterface, total int) *HealLayerCircularStaticPool {
allbinaryLayerFactoryInterface = JavaDesktopDynamic(allbinaryLayerFactoryInterface)

    
    JavaInit_NewAllBinaryLayerCircularPool(&this.AllBinaryLayerCircularPool, javaSelf)
        this.AllBinaryLayerCircularPool.InitAllBinaryLayerCircularPool(allbinaryLayerFactoryInterface, total)
    return this
}


// throws Exception
func (this *HealLayerCircularStaticPool) Visit(sourceLayerInterface IAllBinaryLayer) {
sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

        var healLayer *HealLayer = func() *HealLayer { value := any(this.GetNextInstance()); if value == nil { var zero *HealLayer; return zero }; return value.(*HealLayer) }(); _ = healLayer
        var healthInterfaceCompositeInterface HealthInterfaceCompositeInterface = func() HealthInterfaceCompositeInterface { value := any(sourceLayerInterface); if value == nil { var zero HealthInterfaceCompositeInterface; return zero }; return value.(HealthInterfaceCompositeInterface) }(); _ = healthInterfaceCompositeInterface
        var healthInterface HealthInterface = healthInterfaceCompositeInterface.GetHealthInterface(); _ = healthInterface
        healLayer.Visit(healthInterface)
}
