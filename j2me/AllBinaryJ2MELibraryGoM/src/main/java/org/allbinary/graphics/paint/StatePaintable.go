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

type StatePaintable struct {
javaDesktopSelf any

    Paintable
}

// Implements StateControlledInterface

// The Java class StatePaintable has subclasses so its variables are this interface
type IStatePaintable interface {
    IPaintable
    StatePaintable_() *StatePaintable
    SetState(state int)
}

func (this *StatePaintable) StatePaintable_() *StatePaintable {
    return this
}



func NewStatePaintable() *StatePaintable {
javaObject := new(StatePaintable)
 return JavaInit_NewStatePaintable(javaObject, javaObject) }
func JavaInit_NewStatePaintable(this *StatePaintable, javaSelf any) *StatePaintable {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    return this
}


func (this *StatePaintable) SetState(state int) {
}

func (this *StatePaintable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *StatePaintable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
