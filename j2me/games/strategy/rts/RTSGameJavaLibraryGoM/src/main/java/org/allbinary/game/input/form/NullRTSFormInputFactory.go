/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2003 AllBinary 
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
// GoLazyPackageConverter: moved to the ag Go package (uses ag classes)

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

type NullRTSFormInputFactory struct {
}

var NullRTSFormInputFactory_SINGLETON IRTSFormInput 

func NewNullRTSFormInputFactory() *NullRTSFormInputFactory {
javaObject := new(NullRTSFormInputFactory)
 return JavaInit_NewNullRTSFormInputFactory(javaObject, javaObject) }
func JavaInit_NewNullRTSFormInputFactory(this *NullRTSFormInputFactory, javaSelf any) *NullRTSFormInputFactory {
NullRTSFormInputFactory_EnsureInitialized()

    
    return this
}


func NullRTSFormInputFactory_GetInstance() IRTSFormInput {
NullRTSFormInputFactory_EnsureInitialized()

        return (*NullRTSFormInputFactory_SINGLETON_Access())
}

var NullRTSFormInputFactory_classInit JavaClassInit
func NullRTSFormInputFactory_EnsureInitialized() {
NullRTSFormInputFactory_classInit.Ensure(func() {
NullRTSFormInputFactory_SINGLETON = NewRTSFormInput(BasicGroupFactory_GetInstance().NONE_ARRAY)
})
}
func NullRTSFormInputFactory_SINGLETON_Access() *IRTSFormInput { NullRTSFormInputFactory_EnsureInitialized(); return &NullRTSFormInputFactory_SINGLETON }
