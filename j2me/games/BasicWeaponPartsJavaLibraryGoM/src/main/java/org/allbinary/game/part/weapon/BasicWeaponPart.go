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

type BasicWeaponPart struct {
javaDesktopSelf any

    AnimationInterface IAnimation
    OwnerLayerInterface IAllBinaryLayer
    WeaponProperties *WeaponProperties
    ScoreableInterface ScoreableInterface
    RelativeRelationship IRelativeRelationship
}

// Implements PartInterface, SalvoInterface

// The Java class BasicWeaponPart has subclasses so its variables are this interface
type IBasicWeaponPart interface {
    BasicWeaponPart_() *BasicWeaponPart
    Init(sourceLayerInterface IAllBinaryLayer, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface, relativeRelationship IRelativeRelationship)
    Process(allbinaryLayerManager IAllBinaryLayerManager, angle int16, otherAngle int16)
    ProcessScore(allbinaryLayerManager IAllBinaryLayerManager, angle int16, otherAngle int16, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface)
    GetOwnerLayerInterface() IAllBinaryLayer
    SetOwnerLayerInterface(ownerLayerInterface IAllBinaryLayer)
    GetAnimationInterface() IAnimation
    SetAnimationInterface(animationInterface IAnimation)
    Paint(graphics IGraphics)
    PaintThreed(graphics IGraphics)
    GetWeaponProperties() *WeaponProperties
    SetWeaponProperties(weaponProperties *WeaponProperties)
}

func (this *BasicWeaponPart) BasicWeaponPart_() *BasicWeaponPart {
    return this
}

var BasicWeaponPart_NULL_BASIC_WEAPON_PART IBasicWeaponPart 

func (this *BasicWeaponPart) initFields() {
    this.AnimationInterface = NullAnimationFactory_GetFactoryInstance().GetInstance(0)
    this.OwnerLayerInterface = (*AllBinaryLayer_NULL_ALLBINARY_LAYER_Access())
    this.WeaponProperties = (*WeaponProperties_NULL_WEAPON_PROPERTIES_Access())
    this.ScoreableInterface = NoScoreable_GetInstance()
    this.RelativeRelationship = (*RelativeRelationship_NULL_RELATIVE_RELATIONSHIP_Access())
}


func BasicWeaponPart_CreateBasicWeaponPart(animationInterface IAnimation) IBasicWeaponPart {
animationInterface = JavaDesktopDynamic(animationInterface)

BasicWeaponPart_EnsureInitialized()

        return NewBasicWeaponPart(animationInterface, (*AllBinaryLayer_NULL_ALLBINARY_LAYER_Access()), (*WeaponProperties_NULL_WEAPON_PROPERTIES_Access()), NoScoreable_GetInstance(), (*RelativeRelationship_NULL_RELATIVE_RELATIONSHIP_Access()))
}


func NewBasicWeaponPart(animationInterface IAnimation, sourceLayerInterface IAllBinaryLayer, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface, relativeRelationship IRelativeRelationship) *BasicWeaponPart {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

animationInterface = JavaDesktopDynamic(animationInterface)

sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

relativeRelationship = JavaDesktopDynamic(relativeRelationship)

javaObject := new(BasicWeaponPart)
 return JavaInit_NewBasicWeaponPart(javaObject, javaObject, animationInterface, sourceLayerInterface, weaponProperties, scoreableInterface, relativeRelationship) }
func JavaInit_NewBasicWeaponPart(this *BasicWeaponPart, javaSelf any, animationInterface IAnimation, sourceLayerInterface IAllBinaryLayer, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface, relativeRelationship IRelativeRelationship) *BasicWeaponPart {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

this.javaDesktopSelf = javaSelf

animationInterface = JavaDesktopDynamic(animationInterface)

sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

relativeRelationship = JavaDesktopDynamic(relativeRelationship)

BasicWeaponPart_EnsureInitialized()

    
    this.initFields()
        this.Init(sourceLayerInterface, weaponProperties, scoreableInterface, relativeRelationship)
        this.SetAnimationInterface(animationInterface)
    return this
}


func (this *BasicWeaponPart) Init(sourceLayerInterface IAllBinaryLayer, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface, relativeRelationship IRelativeRelationship) {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

relativeRelationship = JavaDesktopDynamic(relativeRelationship)

        this.SetOwnerLayerInterface(sourceLayerInterface)
        this.SetWeaponProperties(weaponProperties)
        this.ScoreableInterface = scoreableInterface
        this.RelativeRelationship = relativeRelationship
}


// throws Exception
func (this *BasicWeaponPart) Process(allbinaryLayerManager IAllBinaryLayerManager, angle int16, otherAngle int16) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

        JavaDesktopDynamic[IBasicWeaponPart](this).ProcessScore(allbinaryLayerManager, angle, otherAngle, this.GetWeaponProperties(), this.ScoreableInterface)
}


// throws Exception
func (this *BasicWeaponPart) ProcessScore(allbinaryLayerManager IAllBinaryLayerManager, angle int16, otherAngle int16, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface) {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

        panic(errors.New(JavaDesktopString(CommonStrings_GetInstance().NOT_IMPLEMENTED)))
}


func (this *BasicWeaponPart) GetOwnerLayerInterface() IAllBinaryLayer {
        return this.OwnerLayerInterface
}


func (this *BasicWeaponPart) SetOwnerLayerInterface(ownerLayerInterface IAllBinaryLayer) {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

        this.OwnerLayerInterface = ownerLayerInterface
}


func (this *BasicWeaponPart) GetAnimationInterface() IAnimation {
        return this.AnimationInterface
}


func (this *BasicWeaponPart) SetAnimationInterface(animationInterface IAnimation) {
animationInterface = JavaDesktopDynamic(animationInterface)

        this.AnimationInterface = animationInterface
}


func (this *BasicWeaponPart) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        var viewPosition IViewPositionBase = this.GetOwnerLayerInterface().GetViewPosition(); _ = viewPosition
        var viewX int = viewPosition.GetX(); _ = viewX
        var viewY int = viewPosition.GetY(); _ = viewY
        this.AnimationInterface.PaintXY(graphics, viewX, viewY)
}


func (this *BasicWeaponPart) PaintThreed(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}


func (this *BasicWeaponPart) GetWeaponProperties() *WeaponProperties {
        return this.WeaponProperties
}


func (this *BasicWeaponPart) SetWeaponProperties(weaponProperties *WeaponProperties) {
        this.WeaponProperties = weaponProperties
}

var BasicWeaponPart_classInit JavaClassInit
func BasicWeaponPart_EnsureInitialized() {
BasicWeaponPart_classInit.Ensure(func() {
BasicWeaponPart_NULL_BASIC_WEAPON_PART = BasicWeaponPart_CreateBasicWeaponPart(NullAnimationFactory_GetFactoryInstance().GetInstance(0))
})
}
func BasicWeaponPart_NULL_BASIC_WEAPON_PART_Access() *IBasicWeaponPart { BasicWeaponPart_EnsureInitialized(); return &BasicWeaponPart_NULL_BASIC_WEAPON_PART }

func (this *BasicWeaponPart) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *BasicWeaponPart) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
