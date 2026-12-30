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

type CollidableDestroyableDamageableBehavior struct {
javaDesktopSelf any

    CollidableBaseBehavior
    DamageUtil *DamageUtil
}

// The Java class CollidableDestroyableDamageableBehavior has subclasses so its variables are this interface
type ICollidableDestroyableDamageableBehavior interface {
    ICollidableBaseBehavior
    CollidableDestroyableDamageableBehavior_() *CollidableDestroyableDamageableBehavior
    IsCollision(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer) bool
    Collide(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface ICollidableCompositeLayer)
    IsCollisionInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) bool
    CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface)
}

func (this *CollidableDestroyableDamageableBehavior) CollidableDestroyableDamageableBehavior_() *CollidableDestroyableDamageableBehavior {
    return this
}


func (this *CollidableDestroyableDamageableBehavior) initFields() {
    this.DamageUtil = DamageUtil_GetInstance()
}


func NewCollidableDestroyableDamageableBehavior(collidable bool) *CollidableDestroyableDamageableBehavior {
javaObject := new(CollidableDestroyableDamageableBehavior)
 return JavaInit_NewCollidableDestroyableDamageableBehavior(javaObject, javaObject, collidable) }
func JavaInit_NewCollidableDestroyableDamageableBehavior(this *CollidableDestroyableDamageableBehavior, javaSelf any, collidable bool) *CollidableDestroyableDamageableBehavior {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewCollidableBaseBehavior(&this.CollidableBaseBehavior, javaSelf, collidable)
        this.initFields()
    return this
}


func (this *CollidableDestroyableDamageableBehavior) IsCollision(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer) bool {
ownerLayer = JavaDesktopDynamic(ownerLayer)

collisionLayer = JavaDesktopDynamic(collisionLayer)

        if ownerLayer.GetGroupInterface()[0] != collisionLayer.GetGroupInterface()[0] {
            return this.CollidableBaseBehavior.IsCollision(ownerLayer, collisionLayer)
        }
        return false
}


// throws Exception
func (this *CollidableDestroyableDamageableBehavior) Collide(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface ICollidableCompositeLayer) {
ownerLayer = JavaDesktopDynamic(ownerLayer)

collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

        var ownerCollidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(ownerLayer); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = ownerCollidableDestroyableDamageableLayer
        var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = collidableDestroyableDamageableLayer
        ownerCollidableDestroyableDamageableLayer.Damage(collidableDestroyableDamageableLayer.GetDamage(0), 0)
}


func (this *CollidableDestroyableDamageableBehavior) IsCollisionInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) bool {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        ForcedLogUtil_Log("No Longer Used", this)
        return false
}


// throws Exception
func (this *CollidableDestroyableDamageableBehavior) CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        ForcedLogUtil_Log("No Longer Used", this)
}

func (this *CollidableDestroyableDamageableBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CollidableDestroyableDamageableBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
