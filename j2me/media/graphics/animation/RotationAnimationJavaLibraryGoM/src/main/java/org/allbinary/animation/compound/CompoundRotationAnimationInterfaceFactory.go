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

type CompoundRotationAnimationInterfaceFactory struct {
    CompoundAnimationInterfaceFactory
}



func NewCompoundRotationAnimationInterfaceFactory(basicAnimationInterfaceFactoryInterfaceArray []AnimationInterfaceFactoryInterface, animationBehaviorFactory IAnimationBehaviorFactory) *CompoundRotationAnimationInterfaceFactory {
animationBehaviorFactory = JavaDesktopDynamic(animationBehaviorFactory)

javaObject := new(CompoundRotationAnimationInterfaceFactory)
 return JavaInit_NewCompoundRotationAnimationInterfaceFactory(javaObject, javaObject, basicAnimationInterfaceFactoryInterfaceArray, animationBehaviorFactory) }
func JavaInit_NewCompoundRotationAnimationInterfaceFactory(this *CompoundRotationAnimationInterfaceFactory, javaSelf any, basicAnimationInterfaceFactoryInterfaceArray []AnimationInterfaceFactoryInterface, animationBehaviorFactory IAnimationBehaviorFactory) *CompoundRotationAnimationInterfaceFactory {
animationBehaviorFactory = JavaDesktopDynamic(animationBehaviorFactory)

    
        JavaInit_NewCompoundAnimationInterfaceFactory(&this.CompoundAnimationInterfaceFactory, javaSelf, basicAnimationInterfaceFactoryInterfaceArray, animationBehaviorFactory)
        if animationBehaviorFactory == AnimationBehaviorFactory_GetInstance() {
            ForcedLogUtil_Log("Using default AnimationBehaviorFactory with IndexedAnimationFactory", this)
        }
    return this
}


func (this *CompoundRotationAnimationInterfaceFactory) CreateArray(size int) []IAnimation {
        return make([]IAnimation, size)
}


func (this *CompoundRotationAnimationInterfaceFactory) CreateAnimation(animationInterfaceArray []IAnimation) IAnimation {
        return NewCompoundRotationAnimation(func() []IRotationAnimation { value := any(animationInterfaceArray); if value == nil { var zero []IRotationAnimation; return zero }; return value.([]IRotationAnimation) }(), this.AnimationBehaviorFactory.GetOrCreateInstance())
}

