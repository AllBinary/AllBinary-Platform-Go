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

type RectangleFilledAdjustedAnimation struct {
    RectangleFilledAnimation
    OffsetX int
    OffsetY int
}

// Implements ColorCompositeInterface


func (this *RectangleFilledAdjustedAnimation) initFields() {
    
    
}


func NewRectangleFilledAdjustedAnimation(width int, height int, offsetX int, offsetY int, basicColor *BasicColor) *RectangleFilledAdjustedAnimation {
javaObject := new(RectangleFilledAdjustedAnimation)
 return JavaInit_NewRectangleFilledAdjustedAnimation(javaObject, javaObject, width, height, offsetX, offsetY, basicColor) }
func JavaInit_NewRectangleFilledAdjustedAnimation(this *RectangleFilledAdjustedAnimation, javaSelf any, width int, height int, offsetX int, offsetY int, basicColor *BasicColor) *RectangleFilledAdjustedAnimation {
    
        JavaInit_NewRectangleFilledAnimation(&this.RectangleFilledAnimation, javaSelf, width, height, basicColor)
        this.initFields()
        this.OffsetX = offsetX
        this.OffsetY = offsetY
        this.SetBasicColorP(basicColor)
    return this
}


func (this *RectangleFilledAdjustedAnimation) NextFrame() {
}


func (this *RectangleFilledAdjustedAnimation) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        this.BasicSetColorUtil.SetBasicColorP3(graphics, this.GetBasicColorP(), this.GetColor())
        this.RectangleFilledAnimation.PaintXY(graphics, x + this.OffsetX, y + this.OffsetY)
}


func (this *RectangleFilledAdjustedAnimation) SetOffsetX(offsetX int) {
        this.OffsetX = offsetX
}


func (this *RectangleFilledAdjustedAnimation) SetOffsetY(offsetY int) {
        this.OffsetY = offsetY
}


func (this *RectangleFilledAdjustedAnimation) GetBasicColorP() *BasicColor {
        return this.RectangleFilledAnimation.GetBasicColorP()
}


func (this *RectangleFilledAdjustedAnimation) SetBasicColorP(basicColor *BasicColor) {
        this.RectangleFilledAnimation.SetBasicColorP(basicColor)
}

