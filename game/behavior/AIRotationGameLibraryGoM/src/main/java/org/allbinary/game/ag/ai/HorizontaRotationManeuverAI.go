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

type HorizontaRotationManeuverAI struct {
    BasicAI
    CircularIndexUtil *CircularIndexUtil
    CurrentSpeedDivisor int
    RotationAnimationInterface IIndexedAnimation
    BaseVelocityInterface IBasicVelocityProperties
    VelocityInterface VelocityInterface
}

// Implements ArtificialIntelligenceTransitionInterface


func (this *HorizontaRotationManeuverAI) initFields() {
    this.CircularIndexUtil = CircularIndexUtil_CreateInstanceAt(10, Integer_MAX_VALUE)
    this.CurrentSpeedDivisor = 5
    
    
    
}


func NewHorizontaRotationManeuverAI(ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) *HorizontaRotationManeuverAI {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

javaObject := new(HorizontaRotationManeuverAI)
 return JavaInit_NewHorizontaRotationManeuverAI(javaObject, javaObject, ownerLayerInterface, gameInput) }
func JavaInit_NewHorizontaRotationManeuverAI(this *HorizontaRotationManeuverAI, javaSelf any, ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) *HorizontaRotationManeuverAI {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

    
        JavaInit_NewBasicAI(&this.BasicAI, javaSelf, ownerLayerInterface, gameInput)
        this.initFields()
        var rotationAnimationInterfaceCompositeInterface RotationAnimationInterfaceCompositeInterface = func() RotationAnimationInterfaceCompositeInterface { value := any(this.GetOwnerLayerInterface()); if value == nil { var zero RotationAnimationInterfaceCompositeInterface; return zero }; return value.(RotationAnimationInterfaceCompositeInterface) }(); _ = rotationAnimationInterfaceCompositeInterface
        this.RotationAnimationInterface = rotationAnimationInterfaceCompositeInterface.GetRotationAnimationInterface()
        var velocityInterfaceCompositeInterface VelocityInterfaceCompositeInterface = func() VelocityInterfaceCompositeInterface { value := any(this.GetOwnerLayerInterface()); if value == nil { var zero VelocityInterfaceCompositeInterface; return zero }; return value.(VelocityInterfaceCompositeInterface) }(); _ = velocityInterfaceCompositeInterface
        this.BaseVelocityInterface = velocityInterfaceCompositeInterface.GetVelocityProperties()
        this.VelocityInterface = func() VelocityInterface { value := any(this.BaseVelocityInterface); if value == nil { var zero VelocityInterface; return zero }; return value.(VelocityInterface) }()
        var rotationAnimationInterface RotationAnimationInterface = func() RotationAnimationInterface { value := any(this.RotationAnimationInterface); if value == nil { var zero RotationAnimationInterface; return zero }; return value.(RotationAnimationInterface) }(); _ = rotationAnimationInterface
        var angleIncrementInfo *AngleIncrementInfo = rotationAnimationInterface.GetAngleInfoP().GetAngleIncrementInfo(); _ = angleIncrementInfo
        rotationAnimationInterfaceCompositeInterface.SetFrame(int(angleIncrementInfo.RIGHT_FRAME))
    return this
}


func (this *HorizontaRotationManeuverAI) Transition() {
        var rotationAnimationInterface RotationAnimationInterface = func() RotationAnimationInterface { value := any(this.RotationAnimationInterface); if value == nil { var zero RotationAnimationInterface; return zero }; return value.(RotationAnimationInterface) }(); _ = rotationAnimationInterface
        var angleIncrementInfo *AngleIncrementInfo = rotationAnimationInterface.GetAngleInfoP().GetAngleIncrementInfo(); _ = angleIncrementInfo
        var rotationAnimationInterfaceCompositeInterface RotationAnimationInterfaceCompositeInterface = func() RotationAnimationInterfaceCompositeInterface { value := any(this.GetOwnerLayerInterface()); if value == nil { var zero RotationAnimationInterfaceCompositeInterface; return zero }; return value.(RotationAnimationInterfaceCompositeInterface) }(); _ = rotationAnimationInterfaceCompositeInterface
        rotationAnimationInterfaceCompositeInterface.SetFrame(int(angleIncrementInfo.RIGHT_FRAME))
        var allbinaryLayer IAllBinaryLayer = this.GetOwnerLayerInterface(); _ = allbinaryLayer
        allbinaryLayer.SetPosition(allbinaryLayer.GetXP(), 1, allbinaryLayer.GetZP())
}


// throws Exception
func (this *HorizontaRotationManeuverAI) ProcessAI(allBinaryLayerManager IAllBinaryLayerManager) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        var rotationAnimationInterface RotationAnimationInterface = (func() RotationAnimationInterface { value := any(this.RotationAnimationInterface); if value == nil { var zero RotationAnimationInterface; return zero }; return value.(RotationAnimationInterface) }()); _ = rotationAnimationInterface
        var angleIncrementInfo *AngleIncrementInfo = rotationAnimationInterface.GetAngleInfoP().GetAngleIncrementInfo(); _ = angleIncrementInfo
        var frame int = this.RotationAnimationInterface.GetFrame(); _ = frame
        var ownerLayerInterface IAllBinaryLayer = this.GetOwnerLayerInterface(); _ = ownerLayerInterface
        if ownerLayerInterface.GetXP() - ownerLayerInterface.GetWidth() <= 0 && frame == int(angleIncrementInfo.LEFT_FRAME) {
            this.Reverse()
            this.Drop()
        }
        var displayInfo *DisplayInfoSingleton = DisplayInfoSingleton_GetInstance(); _ = displayInfo
        if ownerLayerInterface.GetX2() + ownerLayerInterface.GetWidth() > displayInfo.GetLastWidth() && frame == int(angleIncrementInfo.RIGHT_FRAME) {
            this.Reverse()
            this.Accelerate()
            this.Drop()
        }
        var index int = this.CircularIndexUtil.GetIndex(); _ = index
        if index % this.CurrentSpeedDivisor == 0 && index % 2 == 0 {
            this.BasicAI.ProcessKeyAI(Canvas_UP)
            this.VelocityInterface.LimitMaxXYVelocity(this.VelocityInterface.GetMaxForwardVelocity() / this.CurrentSpeedDivisor)
        }
        this.CircularIndexUtil.Next()
        if frame == int(angleIncrementInfo.LEFT_FRAME) {
            this.BasicAI.ProcessKeyAI(Canvas_KEY_NUM0)
        } else if frame == int(angleIncrementInfo.RIGHT_FRAME) {
            this.BasicAI.ProcessKeyAI(Canvas_KEY_POUND)
        }
}


func (this *HorizontaRotationManeuverAI) Reverse() {
        var rotationAnimationInterface RotationAnimationInterface = func() RotationAnimationInterface { value := any(this.RotationAnimationInterface); if value == nil { var zero RotationAnimationInterface; return zero }; return value.(RotationAnimationInterface) }(); _ = rotationAnimationInterface
        var angleIncrementInfo *AngleIncrementInfo = rotationAnimationInterface.GetAngleInfoP().GetAngleIncrementInfo(); _ = angleIncrementInfo
        var frame int = this.RotationAnimationInterface.GetFrame(); _ = frame
        if frame == int(angleIncrementInfo.LEFT_FRAME) {
            var rotationAnimationInterfaceCompositeInterface RotationAnimationInterfaceCompositeInterface = func() RotationAnimationInterfaceCompositeInterface { value := any(this.GetOwnerLayerInterface()); if value == nil { var zero RotationAnimationInterfaceCompositeInterface; return zero }; return value.(RotationAnimationInterfaceCompositeInterface) }(); _ = rotationAnimationInterfaceCompositeInterface
            rotationAnimationInterfaceCompositeInterface.SetFrame(int(angleIncrementInfo.RIGHT_FRAME))
            this.BaseVelocityInterface.Zero()
        } else if frame == int(angleIncrementInfo.RIGHT_FRAME) {
            var rotationAnimationInterfaceCompositeInterface RotationAnimationInterfaceCompositeInterface = func() RotationAnimationInterfaceCompositeInterface { value := any(this.GetOwnerLayerInterface()); if value == nil { var zero RotationAnimationInterfaceCompositeInterface; return zero }; return value.(RotationAnimationInterfaceCompositeInterface) }(); _ = rotationAnimationInterfaceCompositeInterface
            rotationAnimationInterfaceCompositeInterface.SetFrame(int(angleIncrementInfo.LEFT_FRAME))
            this.BaseVelocityInterface.Zero()
        }
}


func (this *HorizontaRotationManeuverAI) Accelerate() {
        if this.CurrentSpeedDivisor > 1 {
            this.CurrentSpeedDivisor--
        }
}


func (this *HorizontaRotationManeuverAI) Drop() {
        var displayInfo *DisplayInfoSingleton = DisplayInfoSingleton_GetInstance(); _ = displayInfo
        var ownerLayerInterface IAllBinaryLayer = this.GetOwnerLayerInterface(); _ = ownerLayerInterface
        var y int = ownerLayerInterface.GetYP(); _ = y
        if ownerLayerInterface.GetY2() + ownerLayerInterface.GetHeight() > displayInfo.GetLastHeight() {
            y = 0
        } else {
            y += ownerLayerInterface.GetHeight() + 1
        }
        ownerLayerInterface.SetPosition(ownerLayerInterface.GetXP(), y, ownerLayerInterface.GetZP())
}


func (this *HorizontaRotationManeuverAI) GetId() int {
        return ArtificialIntelligence_AI_ID
}
