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

type ColorFillPaintable struct {
javaDesktopSelf any

    ColorFillBasePaintable
    DisplayInfoSingleton *DisplayInfoSingleton
}

// The Java class ColorFillPaintable has subclasses so its variables are this interface
type IColorFillPaintable interface {
    IColorFillBasePaintable
    ColorFillPaintable_() *ColorFillPaintable
    Paint(graphics IGraphics)
}

func (this *ColorFillPaintable) ColorFillPaintable_() *ColorFillPaintable {
    return this
}


func (this *ColorFillPaintable) initFields() {
    this.DisplayInfoSingleton = DisplayInfoSingleton_GetInstance()
}


func NewColorFillPaintable(basicColor *BasicColor) *ColorFillPaintable {
javaObject := new(ColorFillPaintable)
 return JavaInit_NewColorFillPaintable(javaObject, javaObject, basicColor) }
func JavaInit_NewColorFillPaintable(this *ColorFillPaintable, javaSelf any, basicColor *BasicColor) *ColorFillPaintable {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewColorFillBasePaintable(&this.ColorFillBasePaintable, javaSelf, basicColor)
        this.initFields()
    return this
}


func (this *ColorFillPaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        graphics.SetColor(this.ColorP)
        graphics.FillRect(0, 0, this.DisplayInfoSingleton.GetLastWidth(), this.DisplayInfoSingleton.GetLastHeight())
}

func (this *ColorFillPaintable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ColorFillPaintable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
