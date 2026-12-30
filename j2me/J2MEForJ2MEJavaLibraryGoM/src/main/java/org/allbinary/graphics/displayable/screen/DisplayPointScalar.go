/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type DisplayPointScalar struct {
}

var DisplayPointScalar_Instance *DisplayPointScalar 

func NewDisplayPointScalar() *DisplayPointScalar {
javaObject := new(DisplayPointScalar)
 return JavaInit_NewDisplayPointScalar(javaObject, javaObject) }
func JavaInit_NewDisplayPointScalar(this *DisplayPointScalar, javaSelf any) *DisplayPointScalar {
DisplayPointScalar_EnsureInitialized()

    
    return this
}


func DisplayPointScalar_GetInstance() *DisplayPointScalar {
DisplayPointScalar_EnsureInitialized()

        return (*DisplayPointScalar_Instance_Access())
}


func (this *DisplayPointScalar) ProcessX(value int) int {
        return value
}


func (this *DisplayPointScalar) ProcessY(value int) int {
        return value
}


func (this *DisplayPointScalar) Process(point IGPoint) IGPoint {
point = JavaDesktopDynamic(point)

        return point
}


var DisplayPointScalar_classInit JavaClassInit
func DisplayPointScalar_EnsureInitialized() {
DisplayPointScalar_classInit.Ensure(func() {
DisplayPointScalar_Instance = NewDisplayPointScalar()
})
}
func DisplayPointScalar_Instance_Access() **DisplayPointScalar { DisplayPointScalar_EnsureInitialized(); return &DisplayPointScalar_Instance }
