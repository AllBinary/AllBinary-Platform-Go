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

type PickupBehavior struct {
    LogUtil *LogUtil
    CountedIndex int
    OwnerLayerInterface ICollidableCompositeLayer
}

// Implements PickupBehaviorInterface

var PickupBehavior_NULL_PICKUP_BEHAVIOR any 

func (this *PickupBehavior) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    
}


func PickupBehavior_GetNullInstance() *PickupBehavior {
PickupBehavior_EnsureInitialized()

        if (*PickupBehavior_NULL_PICKUP_BEHAVIOR_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*PickupBehavior_NULL_PICKUP_BEHAVIOR_Access()) = NewPickupBehavior(CollidableCompositeLayer_GetNullInstance(), 0)
        }
        return func() *PickupBehavior { value := any((*PickupBehavior_NULL_PICKUP_BEHAVIOR_Access())); if value == nil { var zero *PickupBehavior; return zero }; return value.(*PickupBehavior) }()
}


func NewPickupBehavior(ownerLayerInterface ICollidableCompositeLayer, countedIndex int) *PickupBehavior {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

javaObject := new(PickupBehavior)
 return JavaInit_NewPickupBehavior(javaObject, javaObject, ownerLayerInterface, countedIndex) }
func JavaInit_NewPickupBehavior(this *PickupBehavior, javaSelf any, ownerLayerInterface ICollidableCompositeLayer, countedIndex int) *PickupBehavior {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

PickupBehavior_EnsureInitialized()

    
    this.initFields()
        this.OwnerLayerInterface = ownerLayerInterface
        this.CountedIndex = countedIndex
    return this
}


func (this *PickupBehavior) DoPickup(pickupProcessorInterface PickupProcessorInterface) {
pickupProcessorInterface = JavaDesktopDynamic(pickupProcessorInterface)

        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            this.LogUtil.Put(commonStrings.EXCEPTION, this, "doPickup", e)
                }
            }()
            var healthInterfaceCompositeInterface HealthInterfaceCompositeInterface = func() HealthInterfaceCompositeInterface { value := any(this.OwnerLayerInterface); if value == nil { var zero HealthInterfaceCompositeInterface; return zero }; return value.(HealthInterfaceCompositeInterface) }(); _ = healthInterfaceCompositeInterface
            if healthInterfaceCompositeInterface.GetHealthInterface().IsAlive() {
                pickupProcessorInterface.Process(this.OwnerLayerInterface)
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *PickupBehavior) DoPickupLayer(pickupLayerInterface PickedUpLayerInterface) {
pickupLayerInterface = JavaDesktopDynamic(pickupLayerInterface)

        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            PreLogUtil_PutOE(commonStrings.EXCEPTION, this, "doPickup", e)
                }
            }()
            var pickedUpLayerInterfaceFactoryInterface PickedUpLayerInterfaceFactoryInterface = pickupLayerInterface.GetPickedUpLayerInterfaceFactoryInterface(); _ = pickedUpLayerInterfaceFactoryInterface
            var pickedUpLayerType *PickedUpLayerType = pickedUpLayerInterfaceFactoryInterface.GetPickedUpLayerType(); _ = pickedUpLayerType
            var pickedUpLayerTypeFactory *PickedUpLayerTypeFactory = PickedUpLayerTypeFactory_GetInstance(); _ = pickedUpLayerTypeFactory
            if pickedUpLayerType == pickedUpLayerTypeFactory.BEAM || pickedUpLayerType == pickedUpLayerTypeFactory.MINE || pickedUpLayerType == pickedUpLayerTypeFactory.PROJECTILE || pickedUpLayerType == pickedUpLayerTypeFactory.ENHANCEMENT {
                this.Add(func() CountedPickedUpLayerInterfaceFactoryInterface { value := any(pickedUpLayerInterfaceFactoryInterface); if value == nil { var zero CountedPickedUpLayerInterfaceFactoryInterface; return zero }; return value.(CountedPickedUpLayerInterfaceFactoryInterface) }())
            } else if pickedUpLayerInterfaceFactoryInterface.GetPickedUpLayerType() == pickedUpLayerTypeFactory.PART {
                var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(this.OwnerLayerInterface); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = collidableDestroyableDamageableLayer
                collidableDestroyableDamageableLayer.AddPart(pickedUpLayerInterfaceFactoryInterface)
            } else if pickedUpLayerType == pickedUpLayerTypeFactory.NONE {
            } else {
                var pickupProcessorInterface PickupProcessorInterface = func() PickupProcessorInterface { value := any(pickedUpLayerInterfaceFactoryInterface); if value == nil { var zero PickupProcessorInterface; return zero }; return value.(PickupProcessorInterface) }(); _ = pickupProcessorInterface
                this.DoPickup(pickupProcessorInterface)
            }
            pickupLayerInterface.SetPickedUp()
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *PickupBehavior) Add(countedPickedUpLayerInterfaceFactoryInterface CountedPickedUpLayerInterfaceFactoryInterface) {
countedPickedUpLayerInterfaceFactoryInterface = JavaDesktopDynamic(countedPickedUpLayerInterfaceFactoryInterface)

        var partIndex int = countedPickedUpLayerInterfaceFactoryInterface.GetId() + this.CountedIndex; _ = partIndex
        this.AddAt(countedPickedUpLayerInterfaceFactoryInterface, partIndex)
}


func (this *PickupBehavior) AddAt(countedPickedUpLayerInterfaceFactoryInterface CountedPickedUpLayerInterfaceFactoryInterface, partIndex int) {
countedPickedUpLayerInterfaceFactoryInterface = JavaDesktopDynamic(countedPickedUpLayerInterfaceFactoryInterface)

        var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(this.OwnerLayerInterface); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = collidableDestroyableDamageableLayer
        var countedLayerInterfaceFactory *CountedLayerInterfaceFactoryPart = func() *CountedLayerInterfaceFactoryPart { value := any(collidableDestroyableDamageableLayer.GetPartInterfaceArray()[partIndex]); if value == nil { var zero *CountedLayerInterfaceFactoryPart; return zero }; return value.(*CountedLayerInterfaceFactoryPart) }(); _ = countedLayerInterfaceFactory
        countedLayerInterfaceFactory.SetTotal(countedLayerInterfaceFactory.GetTotal() + countedPickedUpLayerInterfaceFactoryInterface.GetTotal())
}


func (this *PickupBehavior) GetFirstAvailableCountedLayerInterfaceFactory(pickedUpLayerTypeArray []*PickedUpLayerType) *CountedLayerInterfaceFactoryPart {
        var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(this.OwnerLayerInterface); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = collidableDestroyableDamageableLayer
        var partInterfaceArray []PartInterface = collidableDestroyableDamageableLayer.GetPartInterfaceArray(); _ = partInterfaceArray
        var size int = len(partInterfaceArray); _ = size
        var nextCountedLayerInterfaceFactory *CountedLayerInterfaceFactoryPart; _ = nextCountedLayerInterfaceFactory
        var countedPickedUpLayerInterfaceFactory ICountedPickedUpLayerInterfaceFactory; _ = countedPickedUpLayerInterfaceFactory
        for index := int(this.CountedIndex); index < size; index++ {
            nextCountedLayerInterfaceFactory = func() *CountedLayerInterfaceFactoryPart { value := any(collidableDestroyableDamageableLayer.GetPartInterfaceArray()[index]); if value == nil { var zero *CountedLayerInterfaceFactoryPart; return zero }; return value.(*CountedLayerInterfaceFactoryPart) }()
            countedPickedUpLayerInterfaceFactory = nextCountedLayerInterfaceFactory.GetCountedPickedUpLayerInterfaceFactory()
            for index2 := int(len(pickedUpLayerTypeArray)); Java_PreDecrement(&index2) >= 0;  {
                if countedPickedUpLayerInterfaceFactory.GetPickedUpLayerType() == pickedUpLayerTypeArray[index2] {
                    if nextCountedLayerInterfaceFactory.GetTotal() > 0 {
                        return nextCountedLayerInterfaceFactory
                    }
                }
            }
        }
        return (*CountedLayerInterfaceFactoryPart_NULL_COUNTED_LAYER_INTERFACE_FACTORY_Access())
}


// throws Exception
func (this *PickupBehavior) GetCountedLayerInterfaceFactoryForSlot(slotIndex int) *CountedLayerInterfaceFactoryPart {
        var currentSlot int = 0; _ = currentSlot
        var collidableDestroyableDamageableLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(this.OwnerLayerInterface); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = collidableDestroyableDamageableLayer
        var partInterfaceArray []PartInterface = collidableDestroyableDamageableLayer.GetPartInterfaceArray(); _ = partInterfaceArray
        var size int = len(partInterfaceArray); _ = size
        var nextCountedLayerInterfaceFactory *CountedLayerInterfaceFactoryPart; _ = nextCountedLayerInterfaceFactory
        for index := int(this.CountedIndex); index < size; index++ {
            nextCountedLayerInterfaceFactory = func() *CountedLayerInterfaceFactoryPart { value := any(collidableDestroyableDamageableLayer.GetPartInterfaceArray()[index]); if value == nil { var zero *CountedLayerInterfaceFactoryPart; return zero }; return value.(*CountedLayerInterfaceFactoryPart) }()
            if nextCountedLayerInterfaceFactory.GetTotal() > 0 {
                if (int32(currentSlot) == int32(slotIndex)) {
                    return nextCountedLayerInterfaceFactory
                } else {
                    currentSlot++
                }
            }
        }
        return (*CountedLayerInterfaceFactoryPart_NULL_COUNTED_LAYER_INTERFACE_FACTORY_Access())
}


func (this *PickupBehavior) GetCountedIndex() int {
        return this.CountedIndex
}

var PickupBehavior_classInit JavaClassInit
func PickupBehavior_EnsureInitialized() {
PickupBehavior_classInit.Ensure(func() {
PickupBehavior_NULL_PICKUP_BEHAVIOR = NullUtil_GetInstance().NULL_OBJECT
})
}
func PickupBehavior_NULL_PICKUP_BEHAVIOR_Access() *any { PickupBehavior_EnsureInitialized(); return &PickupBehavior_NULL_PICKUP_BEHAVIOR }
