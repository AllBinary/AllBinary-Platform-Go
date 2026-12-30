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

type SimultaneousCompoundIndexedAnimationInterfaceFactory struct {
    CompoundAnimationInterfaceFactory
}



func NewSimultaneousCompoundIndexedAnimationInterfaceFactory(basicAnimationInterfaceFactoryInterfaceArray []AnimationInterfaceFactoryInterface, animationBehaviorFactory IAnimationBehaviorFactory) *SimultaneousCompoundIndexedAnimationInterfaceFactory {
animationBehaviorFactory = JavaDesktopDynamic(animationBehaviorFactory)

javaObject := new(SimultaneousCompoundIndexedAnimationInterfaceFactory)
 return JavaInit_NewSimultaneousCompoundIndexedAnimationInterfaceFactory(javaObject, javaObject, basicAnimationInterfaceFactoryInterfaceArray, animationBehaviorFactory) }
func JavaInit_NewSimultaneousCompoundIndexedAnimationInterfaceFactory(this *SimultaneousCompoundIndexedAnimationInterfaceFactory, javaSelf any, basicAnimationInterfaceFactoryInterfaceArray []AnimationInterfaceFactoryInterface, animationBehaviorFactory IAnimationBehaviorFactory) *SimultaneousCompoundIndexedAnimationInterfaceFactory {
animationBehaviorFactory = JavaDesktopDynamic(animationBehaviorFactory)

    
        JavaInit_NewCompoundAnimationInterfaceFactory(&this.CompoundAnimationInterfaceFactory, javaSelf, basicAnimationInterfaceFactoryInterfaceArray, animationBehaviorFactory)
    return this
}


func (this *SimultaneousCompoundIndexedAnimationInterfaceFactory) CreateArray(size int) []IAnimation {
        return make([]IAnimation, size)
}


func (this *SimultaneousCompoundIndexedAnimationInterfaceFactory) CreateAnimation(animationArray []IAnimation) IAnimation {
        return NewSimultaneousCompoundIndexedAnimation(animationArray, this.AnimationBehaviorFactory.GetOrCreateInstance())
}

