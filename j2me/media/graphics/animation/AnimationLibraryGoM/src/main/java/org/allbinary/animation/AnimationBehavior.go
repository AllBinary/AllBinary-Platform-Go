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

type AnimationBehavior struct {
javaDesktopSelf any

}

// The Java class AnimationBehavior has subclasses so its variables are this interface
type IAnimationBehavior interface {
    AnimationBehavior_() *AnimationBehavior
    Reset()
}

func (this *AnimationBehavior) AnimationBehavior_() *AnimationBehavior {
    return this
}

var AnimationBehavior_Instance IAnimationBehavior 

func NewAnimationBehavior() *AnimationBehavior {
javaObject := new(AnimationBehavior)
 return JavaInit_NewAnimationBehavior(javaObject, javaObject) }
func JavaInit_NewAnimationBehavior(this *AnimationBehavior, javaSelf any) *AnimationBehavior {
this.javaDesktopSelf = javaSelf

AnimationBehavior_EnsureInitialized()

    
    return this
}


func AnimationBehavior_GetInstance() IAnimationBehavior {
AnimationBehavior_EnsureInitialized()

        return (*AnimationBehavior_Instance_Access())
}


func (this *AnimationBehavior) Reset() {
}


var AnimationBehavior_classInit JavaClassInit
func AnimationBehavior_EnsureInitialized() {
AnimationBehavior_classInit.Ensure(func() {
AnimationBehavior_Instance = NewAnimationBehavior()
})
}
func AnimationBehavior_Instance_Access() *IAnimationBehavior { AnimationBehavior_EnsureInitialized(); return &AnimationBehavior_Instance }

func (this *AnimationBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AnimationBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
