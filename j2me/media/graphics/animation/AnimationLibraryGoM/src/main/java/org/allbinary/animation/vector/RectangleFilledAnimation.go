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

type RectangleFilledAnimation struct {
javaDesktopSelf any

    Animation
    WidthP int
    HeightP int
}

// Implements ColorCompositeInterface

// The Java class RectangleFilledAnimation has subclasses so its variables are this interface
type IRectangleFilledAnimation interface {
    IAnimation
    RectangleFilledAnimation_() *RectangleFilledAnimation
    NextFrame()
    PaintXY(graphics IGraphics, x int, y int)
    SetWidth(width int)
    SetHeight(height int)
    GetBasicColorP() *BasicColor
    SetBasicColorP(basicColor *BasicColor)
}

func (this *RectangleFilledAnimation) RectangleFilledAnimation_() *RectangleFilledAnimation {
    return this
}


func (this *RectangleFilledAnimation) initFields() {
    
    
}


func NewRectangleFilledAnimation(width int, height int, basicColor *BasicColor) *RectangleFilledAnimation {
javaObject := new(RectangleFilledAnimation)
 return JavaInit_NewRectangleFilledAnimation(javaObject, javaObject, width, height, basicColor) }
func JavaInit_NewRectangleFilledAnimation(this *RectangleFilledAnimation, javaSelf any, width int, height int, basicColor *BasicColor) *RectangleFilledAnimation {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewAnimation(&this.Animation, javaSelf)
    this.initFields()
        this.WidthP = width
        this.HeightP = height
        JavaDesktopDynamic[IRectangleFilledAnimation](this).SetBasicColorP(basicColor)
    return this
}


func (this *RectangleFilledAnimation) NextFrame() {
}


func (this *RectangleFilledAnimation) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        this.BasicSetColorUtil.SetBasicColorP3(graphics, JavaDesktopDynamic[IRectangleFilledAnimation](this).GetBasicColorP(), this.GetColor())
        graphics.FillRect(x, y, this.WidthP, this.HeightP)
}


func (this *RectangleFilledAnimation) SetWidth(width int) {
        this.WidthP = width
}


func (this *RectangleFilledAnimation) SetHeight(height int) {
        this.HeightP = height
}


func (this *RectangleFilledAnimation) GetBasicColorP() *BasicColor {
        return this.Animation.GetBasicColorP()
}


func (this *RectangleFilledAnimation) SetBasicColorP(basicColor *BasicColor) {
        this.Animation.SetBasicColorP(basicColor)
}


func (this *RectangleFilledAnimation) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *RectangleFilledAnimation) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
