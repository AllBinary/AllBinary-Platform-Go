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

type NullAnimationFactory struct {
    NULL_ANIMATION IAnimation
    EMPTY_ARRAY []IAnimation
}

// Implements AnimationInterfaceFactoryInterface, ProceduralAnimationInterfaceFactoryInterface

var NullAnimationFactory_NULL_NOT_FOR_USE_ANIMATION_FACTORY *NullAnimationFactory 
var NullAnimationFactory_NULL_ANIMATION_FACTORY *NullAnimationFactory 

func (this *NullAnimationFactory) initFields() {
    this.NULL_ANIMATION = NewNullAnimationFactory_Anonymous1(this, NewAnimation())
    this.EMPTY_ARRAY = make([]IAnimation, 0)
}


func NewNullAnimationFactory() *NullAnimationFactory {
javaObject := new(NullAnimationFactory)
 return JavaInit_NewNullAnimationFactory(javaObject, javaObject) }
func JavaInit_NewNullAnimationFactory(this *NullAnimationFactory, javaSelf any) *NullAnimationFactory {
NullAnimationFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func NullAnimationFactory_GetFactoryInstance() *NullAnimationFactory {
NullAnimationFactory_EnsureInitialized()

        return (*NullAnimationFactory_NULL_ANIMATION_FACTORY_Access())
}


func (this *NullAnimationFactory) GetInstance(instanceId int) IAnimation {
        return this.NULL_ANIMATION
}


// throws Exception
func (this *NullAnimationFactory) GetInstanceAnimation(animationInterface IAnimation) IAnimation {
animationInterface = JavaDesktopDynamic(animationInterface)

        return this.NULL_ANIMATION
}


func (this *NullAnimationFactory) SetInitialScale(scaleProperties *ScaleProperties) {
}

// Java anonymous class body: new Animation() { ... }
type NullAnimationFactory_Anonymous1 struct {
    Animation
    Outer *NullAnimationFactory
}

func NewNullAnimationFactory_Anonymous1(outer *NullAnimationFactory, base *Animation) *NullAnimationFactory_Anonymous1 {
javaObject := new(NullAnimationFactory_Anonymous1)
 return JavaInit_NewNullAnimationFactory_Anonymous1(javaObject, javaObject, outer, base) }
func JavaInit_NewNullAnimationFactory_Anonymous1(this *NullAnimationFactory_Anonymous1, javaSelf any, outer *NullAnimationFactory, base *Animation) *NullAnimationFactory_Anonymous1 {
NullAnimationFactory_EnsureInitialized()

    
    this.Animation = *base
this.Animation.JavaDesktopSetSelf(javaSelf)
    this.Outer = outer
    return this
}

    func (jself *NullAnimationFactory_Anonymous1) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        this := jself.Outer
        _ = this
    }


var NullAnimationFactory_classInit JavaClassInit
func NullAnimationFactory_EnsureInitialized() {
NullAnimationFactory_classInit.Ensure(func() {
NullAnimationFactory_NULL_NOT_FOR_USE_ANIMATION_FACTORY = NewNullAnimationFactory()
NullAnimationFactory_NULL_ANIMATION_FACTORY = NewNullAnimationFactory()
})
}
func NullAnimationFactory_NULL_NOT_FOR_USE_ANIMATION_FACTORY_Access() **NullAnimationFactory { NullAnimationFactory_EnsureInitialized(); return &NullAnimationFactory_NULL_NOT_FOR_USE_ANIMATION_FACTORY }
func NullAnimationFactory_NULL_ANIMATION_FACTORY_Access() **NullAnimationFactory { NullAnimationFactory_EnsureInitialized(); return &NullAnimationFactory_NULL_ANIMATION_FACTORY }
