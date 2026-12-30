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

type StringLocationPaintable struct {
    LocationPaintable
    Value string
}


func (this *StringLocationPaintable) initFields() {
    
}


func NewStringLocationPaintable(value string) *StringLocationPaintable {
javaObject := new(StringLocationPaintable)
 return JavaInit_NewStringLocationPaintable(javaObject, javaObject, value) }
func JavaInit_NewStringLocationPaintable(this *StringLocationPaintable, javaSelf any, value string) *StringLocationPaintable {
    
    JavaInit_NewLocationPaintable(&this.LocationPaintable, javaSelf)
    this.initFields()
        this.Value = value
    return this
}


func (this *StringLocationPaintable) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        graphics.DrawString(this.Value, x, y, 0)
}

