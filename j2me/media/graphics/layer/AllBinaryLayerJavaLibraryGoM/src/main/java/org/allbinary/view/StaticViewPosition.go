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

type StaticViewPosition struct {
    ViewPosition
}



func NewStaticViewPosition(x int, y int, z int) *StaticViewPosition {
javaObject := new(StaticViewPosition)
 return JavaInit_NewStaticViewPosition(javaObject, javaObject, x, y, z) }
func JavaInit_NewStaticViewPosition(this *StaticViewPosition, javaSelf any, x int, y int, z int) *StaticViewPosition {
    
        JavaInit_NewViewPosition(&this.ViewPosition, javaSelf, x, y, z)
    return this
}


func (this *StaticViewPosition) GetX() int {
        return this.GetRawX()
}


func (this *StaticViewPosition) GetY() int {
        return this.GetRawY()
}


func (this *StaticViewPosition) GetZ() int {
        return this.GetRawZ()
}

