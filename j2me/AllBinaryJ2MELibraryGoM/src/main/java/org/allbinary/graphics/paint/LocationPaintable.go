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

type LocationPaintable struct {
javaDesktopSelf any

}

// Implements LocationPaintableInterface

// The Java class LocationPaintable has subclasses so its variables are this interface
type ILocationPaintable interface {
    LocationPaintable_() *LocationPaintable
    PaintXY(graphics IGraphics, x int, y int)
}

func (this *LocationPaintable) LocationPaintable_() *LocationPaintable {
    return this
}

var LocationPaintable_Instance ILocationPaintable 

func NewLocationPaintable() *LocationPaintable {
javaObject := new(LocationPaintable)
 return JavaInit_NewLocationPaintable(javaObject, javaObject) }
func JavaInit_NewLocationPaintable(this *LocationPaintable, javaSelf any) *LocationPaintable {
this.javaDesktopSelf = javaSelf

LocationPaintable_EnsureInitialized()

    
    return this
}


func LocationPaintable_GetInstance() ILocationPaintable {
LocationPaintable_EnsureInitialized()

        return (*LocationPaintable_Instance_Access())
}


func (this *LocationPaintable) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

}


var LocationPaintable_classInit JavaClassInit
func LocationPaintable_EnsureInitialized() {
LocationPaintable_classInit.Ensure(func() {
LocationPaintable_Instance = NewLocationPaintable()
})
}
func LocationPaintable_Instance_Access() *ILocationPaintable { LocationPaintable_EnsureInitialized(); return &LocationPaintable_Instance }

func (this *LocationPaintable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *LocationPaintable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
