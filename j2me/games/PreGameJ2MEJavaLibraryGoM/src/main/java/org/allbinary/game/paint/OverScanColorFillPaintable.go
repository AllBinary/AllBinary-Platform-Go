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

type OverScanColorFillPaintable struct {
    ColorFillPaintable
}



func NewOverScanColorFillPaintable(basicColor *BasicColor) *OverScanColorFillPaintable {
javaObject := new(OverScanColorFillPaintable)
 return JavaInit_NewOverScanColorFillPaintable(javaObject, javaObject, basicColor) }
func JavaInit_NewOverScanColorFillPaintable(this *OverScanColorFillPaintable, javaSelf any, basicColor *BasicColor) *OverScanColorFillPaintable {
    
        JavaInit_NewColorFillPaintable(&this.ColorFillPaintable, javaSelf, basicColor)
    return this
}


func (this *OverScanColorFillPaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        graphics.SetColor(this.ColorP)
        graphics.FillRect(-graphics.GetClipX(), -graphics.GetClipY(), this.DisplayInfoSingleton.GetLastWidth() + (graphics.GetClipX() * 2), this.DisplayInfoSingleton.GetLastHeight() + (graphics.GetClipY() * 2))
}

