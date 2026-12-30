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

type CollidableWeaponBehavior struct {
javaDesktopSelf any

    CollidableDestroyableDamageableBehavior
    Collided bool
    CollisionHelper ICollisionHelper
}

// The Java class CollidableWeaponBehavior has subclasses so its variables are this interface
type ICollidableWeaponBehavior interface {
    ICollidableDestroyableDamageableBehavior
    CollidableWeaponBehavior_() *CollidableWeaponBehavior
    Init(sourceLayerInterface IAllBinaryLayer)
    IsCollision(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer) bool
    Collide(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer)
    IsCollisionInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) bool
    CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface)
    GetCollisionTypeWith(layerInterface IAllBinaryLayer) *CollisionType
    IsCollided() bool
    SetCollided(collided bool)
}

func (this *CollidableWeaponBehavior) CollidableWeaponBehavior_() *CollidableWeaponBehavior {
    return this
}

var CollidableWeaponBehavior_NULL_COLLIDABLE_WEAPON_BEHAVIOR any 

func (this *CollidableWeaponBehavior) initFields() {
    
    
}


func CollidableWeaponBehavior_GetNullInstance() ICollidableWeaponBehavior {
CollidableWeaponBehavior_EnsureInitialized()

        if (*CollidableWeaponBehavior_NULL_COLLIDABLE_WEAPON_BEHAVIOR_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*CollidableWeaponBehavior_NULL_COLLIDABLE_WEAPON_BEHAVIOR_Access()) = NewCollidableWeaponBehavior(false)
        }
        return func() ICollidableWeaponBehavior { value := any((*CollidableWeaponBehavior_NULL_COLLIDABLE_WEAPON_BEHAVIOR_Access())); if value == nil { var zero ICollidableWeaponBehavior; return zero }; return value.(ICollidableWeaponBehavior) }()
}


func NewCollidableWeaponBehavior(collidable bool) *CollidableWeaponBehavior {
javaObject := new(CollidableWeaponBehavior)
 return JavaInit_NewCollidableWeaponBehavior(javaObject, javaObject, collidable) }
func JavaInit_NewCollidableWeaponBehavior(this *CollidableWeaponBehavior, javaSelf any, collidable bool) *CollidableWeaponBehavior {
this.javaDesktopSelf = javaSelf

CollidableWeaponBehavior_EnsureInitialized()

    
        JavaInit_NewCollidableDestroyableDamageableBehavior(&this.CollidableDestroyableDamageableBehavior, javaSelf, collidable)
        this.initFields()
        this.SetCollided(false)
        this.SetCollidable(true)
        this.CollisionHelper = CollidableHelperFactory_GetInstance()
    return this
}


func (this *CollidableWeaponBehavior) Init(sourceLayerInterface IAllBinaryLayer) {
sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

        this.SetCollided(false)
        this.CollisionHelper.SetOwnerLayerInterface(sourceLayerInterface)
}


func (this *CollidableWeaponBehavior) IsCollision(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer) bool {
ownerLayer = JavaDesktopDynamic(ownerLayer)

collisionLayer = JavaDesktopDynamic(collisionLayer)

        if this.CollisionHelper.IsCollidable(collisionLayer) {
            if ownerLayer.GetGroupInterface()[0] != collisionLayer.GetGroupInterface()[0] {
                return this.CollidableDestroyableDamageableBehavior.IsCollision(ownerLayer, collisionLayer)
            }
        }
        return false
}


// throws Exception
func (this *CollidableWeaponBehavior) Collide(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer) {
ownerLayer = JavaDesktopDynamic(ownerLayer)

collisionLayer = JavaDesktopDynamic(collisionLayer)

        this.CollidableDestroyableDamageableBehavior.Collide(ownerLayer, collisionLayer)
        this.Collided = true
}


func (this *CollidableWeaponBehavior) IsCollisionInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) bool {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        if this.CollisionHelper.IsCollidable(func() ICollidableCompositeLayer { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero ICollidableCompositeLayer; return zero }; return value.(ICollidableCompositeLayer) }()) {
            var layerInterface IAllBinaryLayer = func() IAllBinaryLayer { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }(); _ = layerInterface
            if ownerLayer.GetGroupInterface()[0] != layerInterface.GetGroupInterface()[0] {
                if this.LayerCollisionUtil.IsCollision(ownerLayer, layerInterface) {
                    return true
                }
            }
        }
        return false
}


// throws Exception
func (this *CollidableWeaponBehavior) CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        var ownerDamageableInterface DamageableInterface = func() DamageableInterface { value := any(ownerLayer); if value == nil { var zero DamageableInterface; return zero }; return value.(DamageableInterface) }(); _ = ownerDamageableInterface
        var damageableInterface DamageableInterface = func() DamageableInterface { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero DamageableInterface; return zero }; return value.(DamageableInterface) }(); _ = damageableInterface
        this.DamageUtil.Process(ownerDamageableInterface, damageableInterface)
        this.Collided = true
}


func (this *CollidableWeaponBehavior) GetCollisionTypeWith(layerInterface IAllBinaryLayer) *CollisionType {
layerInterface = JavaDesktopDynamic(layerInterface)

        return CollisionTypeFactory_GetInstance().COLLISION
}


func (this *CollidableWeaponBehavior) IsCollided() bool {
        return this.Collided
}


func (this *CollidableWeaponBehavior) SetCollided(collided bool) {
        this.Collided = collided
}

var CollidableWeaponBehavior_classInit JavaClassInit
func CollidableWeaponBehavior_EnsureInitialized() {
CollidableWeaponBehavior_classInit.Ensure(func() {
CollidableWeaponBehavior_NULL_COLLIDABLE_WEAPON_BEHAVIOR = NullUtil_GetInstance().NULL_OBJECT
})
}
func CollidableWeaponBehavior_NULL_COLLIDABLE_WEAPON_BEHAVIOR_Access() *any { CollidableWeaponBehavior_EnsureInitialized(); return &CollidableWeaponBehavior_NULL_COLLIDABLE_WEAPON_BEHAVIOR }

func (this *CollidableWeaponBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CollidableWeaponBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
