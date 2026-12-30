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

type SpecialAnimation struct {
javaDesktopSelf any

    IndexedAnimation
}

// Implements SpecialAnimationInterface

// The Java class SpecialAnimation has subclasses so its variables are this interface
type ISpecialAnimation interface {
    IIndexedAnimation
    SpecialAnimation_() *SpecialAnimation
    NextFrame()
    SetLastFrame()
    IsComplete() bool
    Open()
    Close()
    Process()
}

func (this *SpecialAnimation) SpecialAnimation_() *SpecialAnimation {
    return this
}

var SpecialAnimation_NULL_SPECIAL_ANIMATION ISpecialAnimation 


func SpecialAnimation_GetInstance() ISpecialAnimation {
SpecialAnimation_EnsureInitialized()

        return (*SpecialAnimation_NULL_SPECIAL_ANIMATION_Access())
}


func NewSpecialAnimation(animationBehavior IAnimationBehavior) *SpecialAnimation {
animationBehavior = JavaDesktopDynamic(animationBehavior)

javaObject := new(SpecialAnimation)
 return JavaInit_NewSpecialAnimation(javaObject, javaObject, animationBehavior) }
func JavaInit_NewSpecialAnimation(this *SpecialAnimation, javaSelf any, animationBehavior IAnimationBehavior) *SpecialAnimation {
this.javaDesktopSelf = javaSelf

animationBehavior = JavaDesktopDynamic(animationBehavior)

SpecialAnimation_EnsureInitialized()

    
        JavaInit_NewIndexedAnimation(&this.IndexedAnimation, javaSelf, animationBehavior)
    return this
}


func (this *SpecialAnimation) NextFrame() {
        var indexedAnimationBehavior *IndexedAnimationBehavior = (func() *IndexedAnimationBehavior { value := any(this.AnimationBehaviorP); if value == nil { var zero *IndexedAnimationBehavior; return zero }; return value.(*IndexedAnimationBehavior) }()); _ = indexedAnimationBehavior
        indexedAnimationBehavior.LoopIndex++
}


func (this *SpecialAnimation) SetLastFrame() {
}


func (this *SpecialAnimation) IsComplete() bool {
        return false
}


func (this *SpecialAnimation) Open() {
}


func (this *SpecialAnimation) Close() {
}


func (this *SpecialAnimation) Process() {
}

var SpecialAnimation_classInit JavaClassInit
func SpecialAnimation_EnsureInitialized() {
SpecialAnimation_classInit.Ensure(func() {
SpecialAnimation_NULL_SPECIAL_ANIMATION = NewSpecialAnimation(NewIndexedAnimationBehavior(1, 250))
})
}
func SpecialAnimation_NULL_SPECIAL_ANIMATION_Access() *ISpecialAnimation { SpecialAnimation_EnsureInitialized(); return &SpecialAnimation_NULL_SPECIAL_ANIMATION }

func (this *SpecialAnimation) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *SpecialAnimation) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
