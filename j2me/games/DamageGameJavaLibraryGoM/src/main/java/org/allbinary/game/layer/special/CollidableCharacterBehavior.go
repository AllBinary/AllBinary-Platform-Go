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

type CollidableCharacterBehavior struct {
    CollidableDestroyableDamageableBehavior
}



func NewCollidableCharacterBehavior(collidable bool) *CollidableCharacterBehavior {
javaObject := new(CollidableCharacterBehavior)
 return JavaInit_NewCollidableCharacterBehavior(javaObject, javaObject, collidable) }
func JavaInit_NewCollidableCharacterBehavior(this *CollidableCharacterBehavior, javaSelf any, collidable bool) *CollidableCharacterBehavior {
    
        JavaInit_NewCollidableDestroyableDamageableBehavior(&this.CollidableDestroyableDamageableBehavior, javaSelf, collidable)
    return this
}


// throws Exception
func (this *CollidableCharacterBehavior) Collide(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface ICollidableCompositeLayer) {
ownerLayer = JavaDesktopDynamic(ownerLayer)

collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

        var collisionTypeFactory *CollisionTypeFactory = CollisionTypeFactory_GetInstance(); _ = collisionTypeFactory
        var collisionType *CollisionType = collidableInterfaceCompositeInterface.GetCollidableInferface().GetCollisionTypeWith(ownerLayer); _ = collisionType
        if collisionType == collisionTypeFactory.PICKUP {
            var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(ownerLayer); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = collidableDestroyableDamageableLayer
            collidableDestroyableDamageableLayer.GetPickupBehavior().DoPickupLayer(func() PickedUpLayerInterface { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero PickedUpLayerInterface; return zero }; return value.(PickedUpLayerInterface) }())
        } else {
            this.CollidableDestroyableDamageableBehavior.Collide(ownerLayer, collidableInterfaceCompositeInterface)
        }
}


// throws Exception
func (this *CollidableCharacterBehavior) CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        ForcedLogUtil_Log(this.CommonStrings.NOT_IMPLEMENTED, this)
}
