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

type HealPickedUpLayerInterfaceFactory struct {
    PickedUpLayerInterfaceFactory
    Pool *HealLayerCircularStaticPool
}

// Implements PickupProcessorInterface

var HealPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface PickedUpLayerInterfaceFactoryInterface 

func (this *HealPickedUpLayerInterfaceFactory) initFields() {
    this.Pool = NewHealLayerCircularStaticPool(NewHealLayerFactory(), 1)
}


// throws Exception
func HealPickedUpLayerInterfaceFactory_Init() {
HealPickedUpLayerInterfaceFactory_EnsureInitialized()

        (*HealPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access()) = NewHealPickedUpLayerInterfaceFactory()
}


func NewHealPickedUpLayerInterfaceFactory() *HealPickedUpLayerInterfaceFactory {
javaObject := new(HealPickedUpLayerInterfaceFactory)
 return JavaInit_NewHealPickedUpLayerInterfaceFactory(javaObject, javaObject) }
func JavaInit_NewHealPickedUpLayerInterfaceFactory(this *HealPickedUpLayerInterfaceFactory, javaSelf any) *HealPickedUpLayerInterfaceFactory {
HealPickedUpLayerInterfaceFactory_EnsureInitialized()

    
        JavaInit_NewPickedUpLayerInterfaceFactory(&this.PickedUpLayerInterfaceFactory, javaSelf, PickedUpLayerTypeFactory_GetInstance().HEAL, IconLayerFactory_GetInstance(FeaturedAnimationInterfaceFactoryInterfaceFactory_GetInstance().Get(HealthResources_GetInstance().RESOURCE).GetInstance(0), 10, 10), FeaturedAnimationInterfaceFactoryInterfaceFactory_GetInstance().Get(HealthResources_GetInstance().RESOURCE).GetInstance(0))
        this.initFields()
    return this
}


func (this *HealPickedUpLayerInterfaceFactory) GetTotal() int {
        return 1
}


func HealPickedUpLayerInterfaceFactory_GetInstance() PickedUpLayerInterfaceFactoryInterface {
HealPickedUpLayerInterfaceFactory_EnsureInitialized()

        return (*HealPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access())
}


// throws Exception
func (this *HealPickedUpLayerInterfaceFactory) Process(sourceLayerInterface IAllBinaryLayer) {
sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

        this.Pool.Visit(sourceLayerInterface)
}

var HealPickedUpLayerInterfaceFactory_classInit JavaClassInit
func HealPickedUpLayerInterfaceFactory_EnsureInitialized() {
HealPickedUpLayerInterfaceFactory_classInit.Ensure(func() {
HealPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface = (*CountedPickedUpLayerInterfaceFactory_NULL_COUNTED_PICKUP_LAYER_FACTORY_Access())
})
}
func HealPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access() *PickedUpLayerInterfaceFactoryInterface { HealPickedUpLayerInterfaceFactory_EnsureInitialized(); return &HealPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface }
