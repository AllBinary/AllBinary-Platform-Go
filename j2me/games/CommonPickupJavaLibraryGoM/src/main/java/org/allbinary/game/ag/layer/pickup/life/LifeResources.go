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

type LifeResources struct {
    RESOURCE string
}

var LifeResources_SINGLETON *LifeResources 

func (this *LifeResources) initFields() {
    this.RESOURCE = "life_drop_20_by_20.png"
}


func NewLifeResources() *LifeResources {
javaObject := new(LifeResources)
 return JavaInit_NewLifeResources(javaObject, javaObject) }
func JavaInit_NewLifeResources(this *LifeResources, javaSelf any) *LifeResources {
LifeResources_EnsureInitialized()

    
    this.initFields()
    return this
}


func LifeResources_GetInstance() *LifeResources {
LifeResources_EnsureInitialized()

        return (*LifeResources_SINGLETON_Access())
}

var LifeResources_classInit JavaClassInit
func LifeResources_EnsureInitialized() {
LifeResources_classInit.Ensure(func() {
LifeResources_SINGLETON = NewLifeResources()
})
}
func LifeResources_SINGLETON_Access() **LifeResources { LifeResources_EnsureInitialized(); return &LifeResources_SINGLETON }
