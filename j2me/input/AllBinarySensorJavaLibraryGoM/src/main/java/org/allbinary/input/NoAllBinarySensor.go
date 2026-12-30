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

type NoAllBinarySensor struct {
    AllBinarySensor
}

var NoAllBinarySensor_Instance *NoAllBinarySensor 


func NoAllBinarySensor_GetInstance() *NoAllBinarySensor {
NoAllBinarySensor_EnsureInitialized()

        return (*NoAllBinarySensor_Instance_Access())
}


func NewNoAllBinarySensor() *NoAllBinarySensor {
javaObject := new(NoAllBinarySensor)
 return JavaInit_NewNoAllBinarySensor(javaObject, javaObject) }
func JavaInit_NewNoAllBinarySensor(this *NoAllBinarySensor, javaSelf any) *NoAllBinarySensor {
NoAllBinarySensor_EnsureInitialized()

    
    JavaInit_NewAllBinarySensor(&this.AllBinarySensor, javaSelf)
    return this
}


var NoAllBinarySensor_classInit JavaClassInit
func NoAllBinarySensor_EnsureInitialized() {
NoAllBinarySensor_classInit.Ensure(func() {
NoAllBinarySensor_Instance = NewNoAllBinarySensor()
})
}
func NoAllBinarySensor_Instance_Access() **NoAllBinarySensor { NoAllBinarySensor_EnsureInitialized(); return &NoAllBinarySensor_Instance }
