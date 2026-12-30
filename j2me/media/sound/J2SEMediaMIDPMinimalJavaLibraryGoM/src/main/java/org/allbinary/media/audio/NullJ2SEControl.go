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

type NullJ2SEControl struct {
    SampledControl
}



func NewNullJ2SEControl(type_ *Type) *NullJ2SEControl {
javaObject := new(NullJ2SEControl)
 return JavaInit_NewNullJ2SEControl(javaObject, javaObject, type_) }
func JavaInit_NewNullJ2SEControl(this *NullJ2SEControl, javaSelf any, type_ *Type) *NullJ2SEControl {
    
        this.SampledControl = *NewSampledControl(type_)
    return this
}
