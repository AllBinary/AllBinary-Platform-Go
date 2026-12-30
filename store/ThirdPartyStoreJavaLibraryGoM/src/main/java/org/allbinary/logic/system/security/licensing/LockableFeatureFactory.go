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

type LockableFeatureFactory struct {
    List IBasicArrayList
}

var LockableFeatureFactory_Instance *LockableFeatureFactory 

func (this *LockableFeatureFactory) initFields() {
    this.List = NewBasicArrayListD()
}

func NewLockableFeatureFactory() *LockableFeatureFactory {
javaObject := new(LockableFeatureFactory)
 return JavaInit_NewLockableFeatureFactory(javaObject, javaObject) }
func JavaInit_NewLockableFeatureFactory(this *LockableFeatureFactory, javaSelf any) *LockableFeatureFactory {
LockableFeatureFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func LockableFeatureFactory_GetInstance() *LockableFeatureFactory {
LockableFeatureFactory_EnsureInitialized()

        return (*LockableFeatureFactory_Instance_Access())
}


func (this *LockableFeatureFactory) GetList() IBasicArrayList {
        return this.List
}

var LockableFeatureFactory_classInit JavaClassInit
func LockableFeatureFactory_EnsureInitialized() {
LockableFeatureFactory_classInit.Ensure(func() {
LockableFeatureFactory_Instance = NewLockableFeatureFactory()
})
}
func LockableFeatureFactory_Instance_Access() **LockableFeatureFactory { LockableFeatureFactory_EnsureInitialized(); return &LockableFeatureFactory_Instance }
