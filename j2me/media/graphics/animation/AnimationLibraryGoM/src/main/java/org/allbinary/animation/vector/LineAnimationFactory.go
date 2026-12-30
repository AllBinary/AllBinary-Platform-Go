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

type LineAnimationFactory struct {
    BasicColor *BasicColor
}

// Implements AnimationInterfaceFactoryInterface


func (this *LineAnimationFactory) initFields() {
    
}


func NewLineAnimationFactory(basicColor *BasicColor) *LineAnimationFactory {
javaObject := new(LineAnimationFactory)
 return JavaInit_NewLineAnimationFactory(javaObject, javaObject, basicColor) }
func JavaInit_NewLineAnimationFactory(this *LineAnimationFactory, javaSelf any, basicColor *BasicColor) *LineAnimationFactory {
    
    this.initFields()
        this.BasicColor = basicColor
    return this
}


// throws Exception
func (this *LineAnimationFactory) GetInstance(instanceId int) IAnimation {
        return NewLineAnimation(this.BasicColor)
}


func (this *LineAnimationFactory) SetInitialScale(scaleProperties *ScaleProperties) {
}

