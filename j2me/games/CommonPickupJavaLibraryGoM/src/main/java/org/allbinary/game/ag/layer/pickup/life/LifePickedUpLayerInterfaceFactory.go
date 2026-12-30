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

type LifePickedUpLayerInterfaceFactory struct {
    PickedUpLayerInterfaceFactory
    Pool *LifeLayerCircularStaticPool
}

// Implements PickupProcessorInterface

var LifePickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface PickedUpLayerInterfaceFactoryInterface 

func (this *LifePickedUpLayerInterfaceFactory) initFields() {
    this.Pool = NewLifeLayerCircularStaticPool(NewLifeLayerFactory(), 1)
}


// throws Exception
func LifePickedUpLayerInterfaceFactory_Init() {
LifePickedUpLayerInterfaceFactory_EnsureInitialized()

        (*LifePickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access()) = NewLifePickedUpLayerInterfaceFactory()
}


func NewLifePickedUpLayerInterfaceFactory() *LifePickedUpLayerInterfaceFactory {
javaObject := new(LifePickedUpLayerInterfaceFactory)
 return JavaInit_NewLifePickedUpLayerInterfaceFactory(javaObject, javaObject) }
func JavaInit_NewLifePickedUpLayerInterfaceFactory(this *LifePickedUpLayerInterfaceFactory, javaSelf any) *LifePickedUpLayerInterfaceFactory {
LifePickedUpLayerInterfaceFactory_EnsureInitialized()

    
        JavaInit_NewPickedUpLayerInterfaceFactory(&this.PickedUpLayerInterfaceFactory, javaSelf, PickedUpLayerTypeFactory_GetInstance().LIFE, IconLayerFactory_GetInstance(FeaturedAnimationInterfaceFactoryInterfaceFactory_GetInstance().Get(LifeResources_GetInstance().RESOURCE).GetInstance(0), 10, 10), FeaturedAnimationInterfaceFactoryInterfaceFactory_GetInstance().Get(LifeResources_GetInstance().RESOURCE).GetInstance(0))
        this.initFields()
    return this
}


func (this *LifePickedUpLayerInterfaceFactory) GetTotal() int {
        return 1
}


func LifePickedUpLayerInterfaceFactory_GetInstance() PickedUpLayerInterfaceFactoryInterface {
LifePickedUpLayerInterfaceFactory_EnsureInitialized()

        return (*LifePickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access())
}


// throws Exception
func (this *LifePickedUpLayerInterfaceFactory) Process(sourceLayerInterface IAllBinaryLayer) {
sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

        this.Pool.Visit(sourceLayerInterface)
}

var LifePickedUpLayerInterfaceFactory_classInit JavaClassInit
func LifePickedUpLayerInterfaceFactory_EnsureInitialized() {
LifePickedUpLayerInterfaceFactory_classInit.Ensure(func() {
LifePickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface = (*CountedPickedUpLayerInterfaceFactory_NULL_COUNTED_PICKUP_LAYER_FACTORY_Access())
})
}
func LifePickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access() *PickedUpLayerInterfaceFactoryInterface { LifePickedUpLayerInterfaceFactory_EnsureInitialized(); return &LifePickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface }
