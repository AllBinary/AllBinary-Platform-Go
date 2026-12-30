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

type LifeLayerCircularStaticPool struct {
    AllBinaryLayerCircularPool
}



func NewLifeLayerCircularStaticPool(allbinaryLayerFactoryInterface AllBinaryLayerFactoryInterface, total int) *LifeLayerCircularStaticPool {
allbinaryLayerFactoryInterface = JavaDesktopDynamic(allbinaryLayerFactoryInterface)

javaObject := new(LifeLayerCircularStaticPool)
 return JavaInit_NewLifeLayerCircularStaticPool(javaObject, javaObject, allbinaryLayerFactoryInterface, total) }
func JavaInit_NewLifeLayerCircularStaticPool(this *LifeLayerCircularStaticPool, javaSelf any, allbinaryLayerFactoryInterface AllBinaryLayerFactoryInterface, total int) *LifeLayerCircularStaticPool {
allbinaryLayerFactoryInterface = JavaDesktopDynamic(allbinaryLayerFactoryInterface)

    
    JavaInit_NewAllBinaryLayerCircularPool(&this.AllBinaryLayerCircularPool, javaSelf)
        this.AllBinaryLayerCircularPool.InitAllBinaryLayerCircularPool(allbinaryLayerFactoryInterface, total)
    return this
}


// throws Exception
func (this *LifeLayerCircularStaticPool) Visit(sourceLayerInterface IAllBinaryLayer) {
sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

        var lifeLayer *LifeLayer = func() *LifeLayer { value := any(this.GetNextInstance()); if value == nil { var zero *LifeLayer; return zero }; return value.(*LifeLayer) }(); _ = lifeLayer
        var lifeInterfaceCompositeInterface LifeInterfaceCompositeInterface = func() LifeInterfaceCompositeInterface { value := any(sourceLayerInterface); if value == nil { var zero LifeInterfaceCompositeInterface; return zero }; return value.(LifeInterfaceCompositeInterface) }(); _ = lifeInterfaceCompositeInterface
        var lifeInterface *Life = lifeInterfaceCompositeInterface.GetLifeInterface(); _ = lifeInterface
        lifeLayer.Visit(lifeInterface)
}
