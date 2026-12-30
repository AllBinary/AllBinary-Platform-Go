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

type MineCountedPickedUpLayerInterfaceFactory struct {
    CountedPickedUpLayerInterfaceFactory
    WeaponLayerCircularStaticPool *WeaponLayerCircularPool
    WeaponProperties *WeaponProperties
    SmallIntegerSingletonFactory *SmallIntegerSingletonFactory
}

var MineCountedPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface PickedUpLayerInterfaceFactoryInterface 

func (this *MineCountedPickedUpLayerInterfaceFactory) initFields() {
    this.WeaponLayerCircularStaticPool = MineLayerCircularStaticPool_GetInstance()
    this.WeaponProperties = NewWeaponProperties(-1, -1, 0, 8000, int16(Java_Int(10)))
    this.SmallIntegerSingletonFactory = SmallIntegerSingletonFactory_GetInstance()
}


// throws Exception
func MineCountedPickedUpLayerInterfaceFactory_Init() {
MineCountedPickedUpLayerInterfaceFactory_EnsureInitialized()

        (*MineCountedPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access()) = NewMineCountedPickedUpLayerInterfaceFactory()
}


func NewMineCountedPickedUpLayerInterfaceFactory() *MineCountedPickedUpLayerInterfaceFactory {
javaObject := new(MineCountedPickedUpLayerInterfaceFactory)
 return JavaInit_NewMineCountedPickedUpLayerInterfaceFactory(javaObject, javaObject) }
func JavaInit_NewMineCountedPickedUpLayerInterfaceFactory(this *MineCountedPickedUpLayerInterfaceFactory, javaSelf any) *MineCountedPickedUpLayerInterfaceFactory {
MineCountedPickedUpLayerInterfaceFactory_EnsureInitialized()

    
        JavaInit_NewCountedPickedUpLayerInterfaceFactory(&this.CountedPickedUpLayerInterfaceFactory, javaSelf, PickedUpLayerTypeFactory_GetInstance().MINE, IconLayerFactory_GetInstance(FeaturedAnimationInterfaceFactoryInterfaceFactory_GetInstance().Get(MineWeaponResources_GetInstance().DROP_ICON_RESOURCE).GetInstance(0), 10, 10), FeaturedAnimationInterfaceFactoryInterfaceFactory_GetInstance().Get(MineWeaponResources_GetInstance().DROP_RESOURCE).GetInstance(0))
        this.initFields()
    return this
}


func MineCountedPickedUpLayerInterfaceFactory_GetInstance() PickedUpLayerInterfaceFactoryInterface {
MineCountedPickedUpLayerInterfaceFactory_EnsureInitialized()

        return (*MineCountedPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access())
}


func (this *MineCountedPickedUpLayerInterfaceFactory) GetTotal() int {
        return 3
}


// throws Exception
func (this *MineCountedPickedUpLayerInterfaceFactory) GetNextInstance(hashtable *ABHashtable[any, any], x int, y int, z int) IAllBinaryLayer {
        var sourceLayerInterface IAllBinaryLayer = func() IAllBinaryLayer { value := any(hashtable.Get(func() any { value := any(this.SmallIntegerSingletonFactory.GetAt(0)); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }(); _ = sourceLayerInterface
        var angle int = func() int { value := any(hashtable.Get(func() any { value := any(this.SmallIntegerSingletonFactory.GetAt(1)); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero int; return zero }; return value.(int) }(); _ = angle
        var scoreableInterface ScoreableInterface = func() ScoreableInterface { value := any(sourceLayerInterface); if value == nil { var zero ScoreableInterface; return zero }; return value.(ScoreableInterface) }(); _ = scoreableInterface
        return this.WeaponLayerCircularStaticPool.GetInstanceWeaponLayer(sourceLayerInterface, x, y, z, int(angle), 0, this.WeaponProperties, scoreableInterface)
}

var MineCountedPickedUpLayerInterfaceFactory_classInit JavaClassInit
func MineCountedPickedUpLayerInterfaceFactory_EnsureInitialized() {
MineCountedPickedUpLayerInterfaceFactory_classInit.Ensure(func() {
MineCountedPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface = (*CountedPickedUpLayerInterfaceFactory_NULL_COUNTED_PICKUP_LAYER_FACTORY_Access())
})
}
func MineCountedPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface_Access() *PickedUpLayerInterfaceFactoryInterface { MineCountedPickedUpLayerInterfaceFactory_EnsureInitialized(); return &MineCountedPickedUpLayerInterfaceFactory_PickedUpLayerInterfaceFactoryInterface }
