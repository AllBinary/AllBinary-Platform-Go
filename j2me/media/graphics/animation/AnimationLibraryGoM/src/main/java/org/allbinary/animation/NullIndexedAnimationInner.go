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

type NullIndexedAnimationInner struct {
    NullIndexedAnimation
}



func NewNullIndexedAnimationInner() *NullIndexedAnimationInner {
javaObject := new(NullIndexedAnimationInner)
 return JavaInit_NewNullIndexedAnimationInner(javaObject, javaObject) }
func JavaInit_NewNullIndexedAnimationInner(this *NullIndexedAnimationInner, javaSelf any) *NullIndexedAnimationInner {
    
        JavaInit_NewNullIndexedAnimation(&this.NullIndexedAnimation, javaSelf, NewIndexedAnimationBehavior(1, 250))
    return this
}


func (this *NullIndexedAnimationInner) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

}

