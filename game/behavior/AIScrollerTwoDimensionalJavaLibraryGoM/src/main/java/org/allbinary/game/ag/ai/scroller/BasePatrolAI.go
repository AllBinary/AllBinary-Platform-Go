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

type BasePatrolAI struct {
javaDesktopSelf any

    BasicAI
    MaxDistance int
    CurrentDistance int
    XTotalDistance int
    LastKeyDirection int
    KeyDirection int
}

// The Java class BasePatrolAI has subclasses so its variables are this interface
type IBasePatrolAI interface {
    IBasicAI
    BasePatrolAI_() *BasePatrolAI
    Update()
    UpdateTotalDistance()
    ChangeDirectionIfReachedPacingAreaMax()
    NextDirection()
    Disable()
}

func (this *BasePatrolAI) BasePatrolAI_() *BasePatrolAI {
    return this
}

var BasePatrolAI_MAX_DISTANCE int 
var BasePatrolAI_DIRECTION_ARRAY int 
var BasePatrolAI_FIRING_DISTANCE int 
var BasePatrolAI_SPEED int 

func (this *BasePatrolAI) initFields() {
    
    
    
    this.LastKeyDirection = Canvas_RIGHT
    this.KeyDirection = Canvas_RIGHT
}


func NewBasePatrolAI(hashtable *ABHashtable[any, any], ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) *BasePatrolAI {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

javaObject := new(BasePatrolAI)
 return JavaInit_NewBasePatrolAI(javaObject, javaObject, hashtable, ownerLayerInterface, gameInput) }
func JavaInit_NewBasePatrolAI(this *BasePatrolAI, javaSelf any, hashtable *ABHashtable[any, any], ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) *BasePatrolAI {
this.javaDesktopSelf = javaSelf

ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

BasePatrolAI_EnsureInitialized()

    
        JavaInit_NewBasicAI(&this.BasicAI, javaSelf, ownerLayerInterface, gameInput)
        this.initFields()
        this.MaxDistance = func() int { value := any(hashtable.Get((*BasePatrolAI_MAX_DISTANCE_Access()))); if value == nil { var zero int; return zero }; return value.(int) }()
        this.CurrentDistance = int(this.MaxDistance)
    return this
}


func (this *BasePatrolAI) Update() {
        this.UpdateTotalDistance()
        this.ChangeDirectionIfReachedPacingAreaMax()
}


func (this *BasePatrolAI) UpdateTotalDistance() {
        var velocityInterfaceCompositeInterface VelocityInterfaceCompositeInterface = func() VelocityInterfaceCompositeInterface { value := any(this.GetOwnerLayerInterface()); if value == nil { var zero VelocityInterfaceCompositeInterface; return zero }; return value.(VelocityInterfaceCompositeInterface) }(); _ = velocityInterfaceCompositeInterface
        var velocityProperties IBasicVelocityProperties = velocityInterfaceCompositeInterface.GetVelocityProperties(); _ = velocityProperties
        this.XTotalDistance += velocityProperties.GetVelocityXBasicDecimalP().GetScaled()
}


func (this *BasePatrolAI) ChangeDirectionIfReachedPacingAreaMax() {
        var mathUtil *MathUtil = MathUtil_GetInstance(); _ = mathUtil
        var totalDistance int = mathUtil.Abs(this.XTotalDistance); _ = totalDistance
        if totalDistance > this.CurrentDistance {
            JavaDesktopDynamic[IBasePatrolAI](this).NextDirection()
        }
}


func (this *BasePatrolAI) NextDirection() {
        if this.LastKeyDirection == Canvas_LEFT {
            this.KeyDirection = Canvas_RIGHT
            this.LastKeyDirection = this.KeyDirection
            this.XTotalDistance = 0
        } else if this.LastKeyDirection == Canvas_RIGHT {
            this.KeyDirection = Canvas_LEFT
            this.LastKeyDirection = this.KeyDirection
            this.XTotalDistance = 0
        }
}


func (this *BasePatrolAI) Disable() {
}

var BasePatrolAI_classInit JavaClassInit
func BasePatrolAI_EnsureInitialized() {
BasePatrolAI_classInit.Ensure(func() {
BasePatrolAI_MAX_DISTANCE = SmallIntegerSingletonFactory_GetInstance().GetAt(2)
BasePatrolAI_DIRECTION_ARRAY = SmallIntegerSingletonFactory_GetInstance().GetAt(3)
BasePatrolAI_FIRING_DISTANCE = SmallIntegerSingletonFactory_GetInstance().GetAt(4)
BasePatrolAI_SPEED = SmallIntegerSingletonFactory_GetInstance().GetAt(5)
})
}
func BasePatrolAI_MAX_DISTANCE_Access() *int { BasePatrolAI_EnsureInitialized(); return &BasePatrolAI_MAX_DISTANCE }
func BasePatrolAI_DIRECTION_ARRAY_Access() *int { BasePatrolAI_EnsureInitialized(); return &BasePatrolAI_DIRECTION_ARRAY }
func BasePatrolAI_FIRING_DISTANCE_Access() *int { BasePatrolAI_EnsureInitialized(); return &BasePatrolAI_FIRING_DISTANCE }
func BasePatrolAI_SPEED_Access() *int { BasePatrolAI_EnsureInitialized(); return &BasePatrolAI_SPEED }

func (this *BasePatrolAI) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *BasePatrolAI) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
