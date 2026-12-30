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

type StraightMultiProjectileWeaponPart struct {
javaDesktopSelf any

    BasicWeaponPart
    WeaponLayerCircularStaticPool *WeaponLayerCircularPool
    Total int
    NoDecimalTrigTable *NoDecimalTrigTable
}

// The Java class StraightMultiProjectileWeaponPart has subclasses so its variables are this interface
type IStraightMultiProjectileWeaponPart interface {
    IBasicWeaponPart
    StraightMultiProjectileWeaponPart_() *StraightMultiProjectileWeaponPart
    ProcessScore(allbinaryLayerManager IAllBinaryLayerManager, angle int16, otherAngle int16, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface)
}

func (this *StraightMultiProjectileWeaponPart) StraightMultiProjectileWeaponPart_() *StraightMultiProjectileWeaponPart {
    return this
}


func (this *StraightMultiProjectileWeaponPart) initFields() {
    
    
    this.NoDecimalTrigTable = NoDecimalTrigTable_GetInstance()
}


func StraightMultiProjectileWeaponPart_CreateStraightMultiProjectileWeaponPart(animationInterface IAnimation, weaponLayerCircularStaticPool *WeaponLayerCircularPool) IStraightMultiProjectileWeaponPart {
animationInterface = JavaDesktopDynamic(animationInterface)

        return NewStraightMultiProjectileWeaponPart(animationInterface, (*AllBinaryLayer_NULL_ALLBINARY_LAYER_Access()), weaponLayerCircularStaticPool, 2, (*WeaponProperties_NULL_WEAPON_PROPERTIES_Access()), NoScoreable_GetInstance(), (*RelativeRelationship_NULL_RELATIVE_RELATIONSHIP_Access()))
}


func NewStraightMultiProjectileWeaponPart(animationInterface IAnimation, sourceLayerInterface IAllBinaryLayer, weaponLayerCircularStaticPool *WeaponLayerCircularPool, total int, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface, relativeRelationship IRelativeRelationship) *StraightMultiProjectileWeaponPart {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

animationInterface = JavaDesktopDynamic(animationInterface)

sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

relativeRelationship = JavaDesktopDynamic(relativeRelationship)

javaObject := new(StraightMultiProjectileWeaponPart)
 return JavaInit_NewStraightMultiProjectileWeaponPart(javaObject, javaObject, animationInterface, sourceLayerInterface, weaponLayerCircularStaticPool, total, weaponProperties, scoreableInterface, relativeRelationship) }
func JavaInit_NewStraightMultiProjectileWeaponPart(this *StraightMultiProjectileWeaponPart, javaSelf any, animationInterface IAnimation, sourceLayerInterface IAllBinaryLayer, weaponLayerCircularStaticPool *WeaponLayerCircularPool, total int, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface, relativeRelationship IRelativeRelationship) *StraightMultiProjectileWeaponPart {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

this.javaDesktopSelf = javaSelf

animationInterface = JavaDesktopDynamic(animationInterface)

sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

relativeRelationship = JavaDesktopDynamic(relativeRelationship)

    
        JavaInit_NewBasicWeaponPart(&this.BasicWeaponPart, javaSelf, animationInterface, sourceLayerInterface, weaponProperties, scoreableInterface, relativeRelationship)
        this.initFields()
        this.Total = total
        this.WeaponLayerCircularStaticPool = weaponLayerCircularStaticPool
    return this
}


// throws Exception
func (this *StraightMultiProjectileWeaponPart) ProcessScore(allbinaryLayerManager IAllBinaryLayerManager, angle int16, otherAngle int16, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface) {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

        var sourceLayerInterface IAllBinaryLayer = this.GetOwnerLayerInterface(); _ = sourceLayerInterface
        var reducedWidth int = (sourceLayerInterface.GetWidth() * 8 / 10); _ = reducedWidth
        var halfWidth int = (reducedWidth >> 1); _ = halfWidth
        var x int = this.RelativeRelationship.GetX(); _ = x
        var y int = this.RelativeRelationship.GetY(); _ = y
        var sine int64; _ = sine
        var beamX int; _ = beamX
        var cosine int64; _ = cosine
        var beamY int; _ = beamY
        var weaponLayer IWeaponLayer; _ = weaponLayer
        var increment int = reducedWidth / (this.Total - 1); _ = increment
        var next int = -halfWidth; _ = next
        for index := int(0); index < this.Total; index++ {
            sine = (int64(next) * this.NoDecimalTrigTable.Sin(int(angle)))
            beamX = int((sine / int64(this.NoDecimalTrigTable.SCALE)))
            cosine = (int64(next) * this.NoDecimalTrigTable.Cos(int(angle)))
            beamY = -int((cosine / int64(this.NoDecimalTrigTable.SCALE)))
            weaponLayer = this.WeaponLayerCircularStaticPool.GetInstanceWeaponLayer(sourceLayerInterface, x + beamX, y + beamY, 0, int(angle), int(otherAngle), weaponProperties, scoreableInterface)
            allbinaryLayerManager.Append(weaponLayer)
            next += increment
        }
}

func (this *StraightMultiProjectileWeaponPart) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *StraightMultiProjectileWeaponPart) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
