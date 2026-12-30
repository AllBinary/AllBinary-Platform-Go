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

type Paintable struct {
javaDesktopSelf any

}

// Implements PaintableInterface

// The Java class Paintable has subclasses so its variables are this interface
type IPaintable interface {
    Paintable_() *Paintable
    SetBasicColorP(basicColor *BasicColor)
    Paint(graphics IGraphics)
    PaintThreed(graphics IGraphics)
}

func (this *Paintable) Paintable_() *Paintable {
    return this
}


func NewPaintable() *Paintable {
javaObject := new(Paintable)
 return JavaInit_NewPaintable(javaObject, javaObject) }
func JavaInit_NewPaintable(this *Paintable, javaSelf any) *Paintable {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *Paintable) SetBasicColorP(basicColor *BasicColor) {
}


func (this *Paintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}


func (this *Paintable) PaintThreed(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

}

func (this *Paintable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *Paintable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
