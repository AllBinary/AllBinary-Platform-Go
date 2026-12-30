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

type NoOperatingSystem struct {
    GenericOperatingSystem
}

var NoOperatingSystem_NO_OPERATING_SYSTEM IGenericOperatingSystem 


func NewNoOperatingSystem() *NoOperatingSystem {
javaObject := new(NoOperatingSystem)
 return JavaInit_NewNoOperatingSystem(javaObject, javaObject) }
func JavaInit_NewNoOperatingSystem(this *NoOperatingSystem, javaSelf any) *NoOperatingSystem {
NoOperatingSystem_EnsureInitialized()

    
    JavaInit_NewGenericOperatingSystem(&this.GenericOperatingSystem, javaSelf)
    return this
}


var NoOperatingSystem_classInit JavaClassInit
func NoOperatingSystem_EnsureInitialized() {
NoOperatingSystem_classInit.Ensure(func() {
NoOperatingSystem_NO_OPERATING_SYSTEM = NewGenericOperatingSystem()
})
}
func NoOperatingSystem_NO_OPERATING_SYSTEM_Access() *IGenericOperatingSystem { NoOperatingSystem_EnsureInitialized(); return &NoOperatingSystem_NO_OPERATING_SYSTEM }
