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

type IndexedAnimationBehaviorFactory struct {
    AnimationBehaviorFactory
    FrameDelayTime int64
    LoopTotal int
}


func (this *IndexedAnimationBehaviorFactory) initFields() {
    
    
}


func NewIndexedAnimationBehaviorFactory(loopTotal int, frameDelayTime int64) *IndexedAnimationBehaviorFactory {
javaObject := new(IndexedAnimationBehaviorFactory)
 return JavaInit_NewIndexedAnimationBehaviorFactory(javaObject, javaObject, loopTotal, frameDelayTime) }
func JavaInit_NewIndexedAnimationBehaviorFactory(this *IndexedAnimationBehaviorFactory, javaSelf any, loopTotal int, frameDelayTime int64) *IndexedAnimationBehaviorFactory {
    
    JavaInit_NewAnimationBehaviorFactory(&this.AnimationBehaviorFactory, javaSelf)
    this.initFields()
        this.LoopTotal = loopTotal
        this.FrameDelayTime = frameDelayTime
    return this
}


func (this *IndexedAnimationBehaviorFactory) GetOrCreateInstance() IAnimationBehavior {
        return NewIndexedAnimationBehavior(this.LoopTotal, this.FrameDelayTime)
}

