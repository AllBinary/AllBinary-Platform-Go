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

type AllBinarySpriteRotationAnimation struct {
javaDesktopSelf any

    HackRotationSpriteIndexedAnimation
}

// The Java class AllBinarySpriteRotationAnimation has subclasses so its variables are this interface
type IAllBinarySpriteRotationAnimation interface {
    IHackRotationSpriteIndexedAnimation
    AllBinarySpriteRotationAnimation_() *AllBinarySpriteRotationAnimation
    NextRotation()
    PreviousRotation()
    SetFrameByDirection(direction *Direction)
    SetFrameToAngle(angle IAngle)
    SetFrame(index int)
    AdjustFrameToAngle(angle IAngle)
    AdjustFrame(angle int16)
}

func (this *AllBinarySpriteRotationAnimation) AllBinarySpriteRotationAnimation_() *AllBinarySpriteRotationAnimation {
    return this
}



func NewAllBinarySpriteRotationAnimation(sprite ISprite, image IImage, animationBehavior IAnimationBehavior) *AllBinarySpriteRotationAnimation {
sprite = JavaDesktopDynamic(sprite)

image = JavaDesktopDynamic(image)

animationBehavior = JavaDesktopDynamic(animationBehavior)

javaObject := new(AllBinarySpriteRotationAnimation)
 return JavaInit_NewAllBinarySpriteRotationAnimation(javaObject, javaObject, sprite, image, animationBehavior) }
func JavaInit_NewAllBinarySpriteRotationAnimation(this *AllBinarySpriteRotationAnimation, javaSelf any, sprite ISprite, image IImage, animationBehavior IAnimationBehavior) *AllBinarySpriteRotationAnimation {
this.javaDesktopSelf = javaSelf

sprite = JavaDesktopDynamic(sprite)

image = JavaDesktopDynamic(image)

animationBehavior = JavaDesktopDynamic(animationBehavior)

    
        JavaInit_NewHackRotationSpriteIndexedAnimation(&this.HackRotationSpriteIndexedAnimation, javaSelf, sprite, image, AngleInfo_GetInstance(int16((int(AngleFactory_GetInstance().TOTAL_ANGLE) / sprite.GetRawFrameCount()))), animationBehavior)
        this.AngleInfo.AdjustAngle(this.Sprite.GetFrame())
    return this
}


func (this *AllBinarySpriteRotationAnimation) NextRotation() {
        this.Sprite.NextFrame()
        this.AngleInfo.AdjustAngle(this.Sprite.GetFrame())
}


func (this *AllBinarySpriteRotationAnimation) PreviousRotation() {
        this.Sprite.PrevFrame()
        this.AngleInfo.AdjustAngle(this.Sprite.GetFrame())
}


func (this *AllBinarySpriteRotationAnimation) SetFrameByDirection(direction *Direction) {
        var angle IAngle = this.DirectionUtil.GetFrameAngle(direction); _ = angle
        this.AdjustFrameToAngle(angle)
}


func (this *AllBinarySpriteRotationAnimation) SetFrameToAngle(angle IAngle) {
angle = JavaDesktopDynamic(angle)

        this.AdjustFrameToAngle(angle)
}


func (this *AllBinarySpriteRotationAnimation) SetFrame(index int) {
        this.Sprite.SetFrame(index)
        this.AngleInfo.AdjustAngle(this.GetFrame())
}


func (this *AllBinarySpriteRotationAnimation) AdjustFrameToAngle(angle IAngle) {
angle = JavaDesktopDynamic(angle)

        this.AdjustFrame(angle.GetValue())
}


func (this *AllBinarySpriteRotationAnimation) AdjustFrame(angle int16) {
        this.SetFrame(this.FrameUtil.GetFrameForAngle(angle, int(this.AngleInfo.GetAngleIncrementInfo().GetAngleIncrement())))
}

func (this *AllBinarySpriteRotationAnimation) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AllBinarySpriteRotationAnimation) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
