/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type NamedAngle struct {
    Angle
    Name string
}


func (this *NamedAngle) initFields() {
    
}


func NewNamedAngle(angle int16, name string) *NamedAngle {
javaObject := new(NamedAngle)
 return JavaInit_NewNamedAngle(javaObject, javaObject, angle, name) }
func JavaInit_NewNamedAngle(this *NamedAngle, javaSelf any, angle int16, name string) *NamedAngle {
    
        JavaInit_NewAngle(&this.Angle, javaSelf, angle)
        this.initFields()
        this.Name = name
    return this
}

