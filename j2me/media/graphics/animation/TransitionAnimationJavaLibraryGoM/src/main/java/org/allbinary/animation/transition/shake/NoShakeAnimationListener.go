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

type NoShakeAnimationListener struct {
    ShakeAnimationListener
}

var NoShakeAnimationListener_NO_SHAKE_ANIMATION_LISTENER IShakeAnimationListener 

func NewNoShakeAnimationListener() *NoShakeAnimationListener {
javaObject := new(NoShakeAnimationListener)
 return JavaInit_NewNoShakeAnimationListener(javaObject, javaObject) }
func JavaInit_NewNoShakeAnimationListener(this *NoShakeAnimationListener, javaSelf any) *NoShakeAnimationListener {
NoShakeAnimationListener_EnsureInitialized()

    
    JavaInit_NewShakeAnimationListener(&this.ShakeAnimationListener, javaSelf)
    return this
}

var NoShakeAnimationListener_classInit JavaClassInit
func NoShakeAnimationListener_EnsureInitialized() {
NoShakeAnimationListener_classInit.Ensure(func() {
NoShakeAnimationListener_NO_SHAKE_ANIMATION_LISTENER = NewNoShakeAnimationListener()
})
}
func NoShakeAnimationListener_NO_SHAKE_ANIMATION_LISTENER_Access() *IShakeAnimationListener { NoShakeAnimationListener_EnsureInitialized(); return &NoShakeAnimationListener_NO_SHAKE_ANIMATION_LISTENER }
