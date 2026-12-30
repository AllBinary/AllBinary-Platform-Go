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

type ColorLessVectorAnimation struct {
    VectorAnimation
}



func NewColorLessVectorAnimation(currentPoints [][][]int, animationBehavior IAnimationBehavior) *ColorLessVectorAnimation {
animationBehavior = JavaDesktopDynamic(animationBehavior)

javaObject := new(ColorLessVectorAnimation)
 return JavaInit_NewColorLessVectorAnimation(javaObject, javaObject, currentPoints, animationBehavior) }
func JavaInit_NewColorLessVectorAnimation(this *ColorLessVectorAnimation, javaSelf any, currentPoints [][][]int, animationBehavior IAnimationBehavior) *ColorLessVectorAnimation {
animationBehavior = JavaDesktopDynamic(animationBehavior)

    
        JavaInit_NewVectorAnimation(&this.VectorAnimation, javaSelf, currentPoints, BasicColorFactory_GetInstance().WHITE, animationBehavior)
    return this
}


func (this *ColorLessVectorAnimation) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        this.PaintVectors(graphics, x, y)
}
