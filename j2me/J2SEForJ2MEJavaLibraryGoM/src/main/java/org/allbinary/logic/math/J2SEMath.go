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

type J2SEMath struct {
}

var J2SEMath_Instance *J2SEMath 

func NewJ2SEMath() *J2SEMath {
javaObject := new(J2SEMath)
 return JavaInit_NewJ2SEMath(javaObject, javaObject) }
func JavaInit_NewJ2SEMath(this *J2SEMath, javaSelf any) *J2SEMath {
J2SEMath_EnsureInitialized()

    
    return this
}


func J2SEMath_GetInstance() *J2SEMath {
J2SEMath_EnsureInitialized()

        return (*J2SEMath_Instance_Access())
}


func (this *J2SEMath) Round(value float32) int {
        return int(math.Floor(float64(value) + 0.5))
}


func (this *J2SEMath) Abs(value float32) float32 {
        return func() float32 { if (value < 0.0) { return -value }; return value }()
}


func (this *J2SEMath) Absdouble(value float64) float64 {
        return func() float64 { if (value < 0.0) { return -value }; return value }()
}


var J2SEMath_classInit JavaClassInit
func J2SEMath_EnsureInitialized() {
J2SEMath_classInit.Ensure(func() {
J2SEMath_Instance = NewJ2SEMath()
})
}
func J2SEMath_Instance_Access() **J2SEMath { J2SEMath_EnsureInitialized(); return &J2SEMath_Instance }
