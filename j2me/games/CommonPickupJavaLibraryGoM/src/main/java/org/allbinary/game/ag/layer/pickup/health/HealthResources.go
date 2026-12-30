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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type HealthResources struct {
    RESOURCE string
}

var HealthResources_SINGLETON *HealthResources 

func (this *HealthResources) initFields() {
    this.RESOURCE = "health_drop_20_by_20.png"
}


func NewHealthResources() *HealthResources {
javaObject := new(HealthResources)
 return JavaInit_NewHealthResources(javaObject, javaObject) }
func JavaInit_NewHealthResources(this *HealthResources, javaSelf any) *HealthResources {
HealthResources_EnsureInitialized()

    
    this.initFields()
    return this
}


func HealthResources_GetInstance() *HealthResources {
HealthResources_EnsureInitialized()

        return (*HealthResources_SINGLETON_Access())
}

var HealthResources_classInit JavaClassInit
func HealthResources_EnsureInitialized() {
HealthResources_classInit.Ensure(func() {
HealthResources_SINGLETON = NewHealthResources()
})
}
func HealthResources_SINGLETON_Access() **HealthResources { HealthResources_EnsureInitialized(); return &HealthResources_SINGLETON }
