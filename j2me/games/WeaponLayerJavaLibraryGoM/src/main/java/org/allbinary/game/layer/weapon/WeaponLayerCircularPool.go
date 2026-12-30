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

type WeaponLayerCircularPool struct {
    AllBinaryLayerCircularPool
}



func NewWeaponLayerCircularPool() *WeaponLayerCircularPool {
javaObject := new(WeaponLayerCircularPool)
 return JavaInit_NewWeaponLayerCircularPool(javaObject, javaObject) }
func JavaInit_NewWeaponLayerCircularPool(this *WeaponLayerCircularPool, javaSelf any) *WeaponLayerCircularPool {
    
    JavaInit_NewAllBinaryLayerCircularPool(&this.AllBinaryLayerCircularPool, javaSelf)
    return this
}


// throws Exception
func (this *WeaponLayerCircularPool) GetInstanceWeaponLayer(sourceLayerInterface IAllBinaryLayer, x int, y int, z int, angle int, otherAngle int, weaponProperties *WeaponProperties, scoreable ScoreableInterface) IWeaponLayer {
scoreable = JavaDesktopDynamic(scoreable)

sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

        var weaponLayer IWeaponLayer = func() IWeaponLayer { value := any(this.AllBinaryLayerCircularPool.GetNextInstance()); if value == nil { var zero IWeaponLayer; return zero }; return value.(IWeaponLayer) }(); _ = weaponLayer
        weaponLayer.InitXYZ(x, y, z)
        weaponLayer.Init(sourceLayerInterface, angle, otherAngle, weaponProperties, scoreable)
        return weaponLayer
}
