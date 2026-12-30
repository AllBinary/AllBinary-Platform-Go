/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type AnimationBehaviorFactory struct {
javaDesktopSelf any

}

// The Java class AnimationBehaviorFactory has subclasses so its variables are this interface
type IAnimationBehaviorFactory interface {
    AnimationBehaviorFactory_() *AnimationBehaviorFactory
    GetOrCreateInstance() IAnimationBehavior
}

func (this *AnimationBehaviorFactory) AnimationBehaviorFactory_() *AnimationBehaviorFactory {
    return this
}

var AnimationBehaviorFactory_Instance IAnimationBehaviorFactory 

func NewAnimationBehaviorFactory() *AnimationBehaviorFactory {
javaObject := new(AnimationBehaviorFactory)
 return JavaInit_NewAnimationBehaviorFactory(javaObject, javaObject) }
func JavaInit_NewAnimationBehaviorFactory(this *AnimationBehaviorFactory, javaSelf any) *AnimationBehaviorFactory {
this.javaDesktopSelf = javaSelf

AnimationBehaviorFactory_EnsureInitialized()

    
    return this
}


func AnimationBehaviorFactory_GetInstance() IAnimationBehaviorFactory {
AnimationBehaviorFactory_EnsureInitialized()

        return (*AnimationBehaviorFactory_Instance_Access())
}


func (this *AnimationBehaviorFactory) GetOrCreateInstance() IAnimationBehavior {
        return AnimationBehavior_GetInstance()
}


var AnimationBehaviorFactory_classInit JavaClassInit
func AnimationBehaviorFactory_EnsureInitialized() {
AnimationBehaviorFactory_classInit.Ensure(func() {
AnimationBehaviorFactory_Instance = NewAnimationBehaviorFactory()
})
}
func AnimationBehaviorFactory_Instance_Access() *IAnimationBehaviorFactory { AnimationBehaviorFactory_EnsureInitialized(); return &AnimationBehaviorFactory_Instance }

func (this *AnimationBehaviorFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AnimationBehaviorFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
