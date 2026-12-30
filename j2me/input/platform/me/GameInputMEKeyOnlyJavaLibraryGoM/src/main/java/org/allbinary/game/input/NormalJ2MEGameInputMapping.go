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

type NormalJ2MEGameInputMapping struct {
    J2MEGameInputMapping
}


func NewNormalJ2MEGameInputMapping() *NormalJ2MEGameInputMapping {
javaObject := new(NormalJ2MEGameInputMapping)
 return JavaInit_NewNormalJ2MEGameInputMapping(javaObject, javaObject) }
func JavaInit_NewNormalJ2MEGameInputMapping(this *NormalJ2MEGameInputMapping, javaSelf any) *NormalJ2MEGameInputMapping {
    
    JavaInit_NewJ2MEGameInputMapping(&this.J2MEGameInputMapping, javaSelf)
    return this
}


func (this *NormalJ2MEGameInputMapping) GetDefault() *InputToGameKeyMapping {
        return NewNormalJ2MEDefaultGameInputMapping().GetInputMapping()
}

