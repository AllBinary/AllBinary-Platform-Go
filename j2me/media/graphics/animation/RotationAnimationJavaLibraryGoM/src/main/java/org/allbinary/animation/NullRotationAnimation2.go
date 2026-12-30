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

type NullRotationAnimation2 struct {
    NullRotationAnimation
}



func NewNullRotationAnimation2() *NullRotationAnimation2 {
javaObject := new(NullRotationAnimation2)
 return JavaInit_NewNullRotationAnimation2(javaObject, javaObject) }
func JavaInit_NewNullRotationAnimation2(this *NullRotationAnimation2, javaSelf any) *NullRotationAnimation2 {
    
        JavaInit_NewNullRotationAnimation(&this.NullRotationAnimation, javaSelf, AngleInfo_GetInstance(AngleFactory_GetInstance().QUARTER_TOTAL_ANGLE), CircularIndexUtil_CreateInstance(4), NewIndexedAnimationBehavior(1, 250))
    return this
}


func (this *NullRotationAnimation2) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

}

