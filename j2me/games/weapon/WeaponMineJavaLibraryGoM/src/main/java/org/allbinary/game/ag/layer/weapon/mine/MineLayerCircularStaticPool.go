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

type MineLayerCircularStaticPool struct {
}

var MineLayerCircularStaticPool_WEAPON_LAYER_CIRCULAR_STATIC_POOL *WeaponLayerCircularPool 

func NewMineLayerCircularStaticPool() *MineLayerCircularStaticPool {
javaObject := new(MineLayerCircularStaticPool)
 return JavaInit_NewMineLayerCircularStaticPool(javaObject, javaObject) }
func JavaInit_NewMineLayerCircularStaticPool(this *MineLayerCircularStaticPool, javaSelf any) *MineLayerCircularStaticPool {
MineLayerCircularStaticPool_EnsureInitialized()

    
    return this
}


// throws Exception
func MineLayerCircularStaticPool_Init(viewPositionFactoryInterface ViewPositionFactoryInterface) {
viewPositionFactoryInterface = JavaDesktopDynamic(viewPositionFactoryInterface)

MineLayerCircularStaticPool_EnsureInitialized()

        MineCountedPickedUpLayerInterfaceFactory_Init()
        (*MineLayerCircularStaticPool_WEAPON_LAYER_CIRCULAR_STATIC_POOL_Access()).InitAllBinaryLayerCircularPool(NewMineLayerFactory(viewPositionFactoryInterface), 20)
}


func MineLayerCircularStaticPool_GetInstance() *WeaponLayerCircularPool {
MineLayerCircularStaticPool_EnsureInitialized()

        return (*MineLayerCircularStaticPool_WEAPON_LAYER_CIRCULAR_STATIC_POOL_Access())
}

var MineLayerCircularStaticPool_classInit JavaClassInit
func MineLayerCircularStaticPool_EnsureInitialized() {
MineLayerCircularStaticPool_classInit.Ensure(func() {
MineLayerCircularStaticPool_WEAPON_LAYER_CIRCULAR_STATIC_POOL = NewWeaponLayerCircularPool()
})
}
func MineLayerCircularStaticPool_WEAPON_LAYER_CIRCULAR_STATIC_POOL_Access() **WeaponLayerCircularPool { MineLayerCircularStaticPool_EnsureInitialized(); return &MineLayerCircularStaticPool_WEAPON_LAYER_CIRCULAR_STATIC_POOL }
