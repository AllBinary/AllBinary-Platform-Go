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

type CollidableVehicleBehavior struct {
javaDesktopSelf any

    CollidableDestroyableDamageableBehavior
    TotalImpactVelocity int64
    HalfImpactVelocityX int64
    HalfImpactVelocityY int64
}

// The Java class CollidableVehicleBehavior has subclasses so its variables are this interface
type ICollidableVehicleBehavior interface {
    ICollidableDestroyableDamageableBehavior
    CollidableVehicleBehavior_() *CollidableVehicleBehavior
    Collide(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface ICollidableCompositeLayer)
    CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface)
    CollideVehicle(ownerLayer ICollidableCompositeLayer, vehiclePropertiesCompositeInterface VehiclePropertiesCompositeInterface)
    CollideFriction(vehiclePropertiesCompositeInterface VehiclePropertiesCompositeInterface)
}

func (this *CollidableVehicleBehavior) CollidableVehicleBehavior_() *CollidableVehicleBehavior {
    return this
}


func (this *CollidableVehicleBehavior) initFields() {
    this.TotalImpactVelocity = 0
    
    
}


func NewCollidableVehicleBehavior(collidable bool) *CollidableVehicleBehavior {
javaObject := new(CollidableVehicleBehavior)
 return JavaInit_NewCollidableVehicleBehavior(javaObject, javaObject, collidable) }
func JavaInit_NewCollidableVehicleBehavior(this *CollidableVehicleBehavior, javaSelf any, collidable bool) *CollidableVehicleBehavior {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewCollidableDestroyableDamageableBehavior(&this.CollidableDestroyableDamageableBehavior, javaSelf, collidable)
        this.initFields()
    return this
}


// throws Exception
func (this *CollidableVehicleBehavior) Collide(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface ICollidableCompositeLayer) {
ownerLayer = JavaDesktopDynamic(ownerLayer)

collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

        var collisionTypeFactory *CollisionTypeFactory = CollisionTypeFactory_GetInstance(); _ = collisionTypeFactory
        var collisionType *CollisionType = collidableInterfaceCompositeInterface.GetCollidableInferface().GetCollisionTypeWith(ownerLayer); _ = collisionType
        if collisionType == collisionTypeFactory.PICKUP {
            var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = (func() ICollidableDestroyableDamageableLayer { value := any(ownerLayer); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }()); _ = collidableDestroyableDamageableLayer
            collidableDestroyableDamageableLayer.GetPickupBehavior().DoPickupLayer(func() PickedUpLayerInterface { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero PickedUpLayerInterface; return zero }; return value.(PickedUpLayerInterface) }())
        } else if collisionType == collisionTypeFactory.COLLISION {
            this.CollidableDestroyableDamageableBehavior.Collide(ownerLayer, collidableInterfaceCompositeInterface)
        } else {
            this.CollideVehicle(ownerLayer, func() VehiclePropertiesCompositeInterface { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero VehiclePropertiesCompositeInterface; return zero }; return value.(VehiclePropertiesCompositeInterface) }())
        }
}


func (this *CollidableVehicleBehavior) CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        ForcedLogUtil_Log("Don't Use Interface Version It Is Slower", this)
}


func (this *CollidableVehicleBehavior) CollideVehicle(ownerLayer ICollidableCompositeLayer, vehiclePropertiesCompositeInterface VehiclePropertiesCompositeInterface) {
vehiclePropertiesCompositeInterface = JavaDesktopDynamic(vehiclePropertiesCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        var ownerVehicleLayerInterface VehiclePropertiesCompositeInterface = (func() VehiclePropertiesCompositeInterface { value := any(ownerLayer); if value == nil { var zero VehiclePropertiesCompositeInterface; return zero }; return value.(VehiclePropertiesCompositeInterface) }()); _ = ownerVehicleLayerInterface
        var ownerVehicleProperties *VehicleProperties = ownerVehicleLayerInterface.GetVehicleProperties(); _ = ownerVehicleProperties
        var vehicleProperties *VehicleProperties = vehiclePropertiesCompositeInterface.GetVehicleProperties(); _ = vehicleProperties
        var impactVelocityX int64 = ownerVehicleProperties.GetVelocityProperties().GetVelocityXBasicDecimalP().GetUnscaled() - vehicleProperties.GetVelocityProperties().GetVelocityXBasicDecimalP().GetUnscaled(); _ = impactVelocityX
        var impactVelocityY int64 = ownerVehicleProperties.GetVelocityProperties().GetVelocityYBasicDecimalP().GetUnscaled() - vehicleProperties.GetVelocityProperties().GetVelocityYBasicDecimalP().GetUnscaled(); _ = impactVelocityY
        if impactVelocityX != 0 {
            this.HalfImpactVelocityX = (impactVelocityX >> 1)
            ownerVehicleProperties.GetVelocityProperties().GetVelocityXBasicDecimalP().Addlong(this.HalfImpactVelocityX)
            vehicleProperties.GetVelocityProperties().GetVelocityXBasicDecimalP().Addlong(this.HalfImpactVelocityX)
        } else {
        }
        if impactVelocityY != 0 {
            this.HalfImpactVelocityY = (impactVelocityY >> 1)
            ownerVehicleProperties.GetVelocityProperties().GetVelocityYBasicDecimalP().Addlong(this.HalfImpactVelocityY)
            vehicleProperties.GetVelocityProperties().GetVelocityXBasicDecimalP().Addlong(this.HalfImpactVelocityY)
        } else {
        }
        this.CollideFriction(ownerVehicleLayerInterface)
        this.CollideFriction(vehiclePropertiesCompositeInterface)
        this.TotalImpactVelocity = impactVelocityX + impactVelocityY
}


func (this *CollidableVehicleBehavior) CollideFriction(vehiclePropertiesCompositeInterface VehiclePropertiesCompositeInterface) {
vehiclePropertiesCompositeInterface = JavaDesktopDynamic(vehiclePropertiesCompositeInterface)

        var vehicleFrictionProperties *VehicleFrictionProperties = vehiclePropertiesCompositeInterface.GetVehicleProperties().GetVehicleFrictionProperties(); _ = vehicleFrictionProperties
        vehiclePropertiesCompositeInterface.GetVehicleProperties().GetVehicleFrictionProperties().Friction(vehiclePropertiesCompositeInterface.GetVehicleProperties().GetVelocityProperties(), vehicleFrictionProperties.GetCrashFrictionNominator())
}

func (this *CollidableVehicleBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CollidableVehicleBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
