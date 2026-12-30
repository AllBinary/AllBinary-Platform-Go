/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2026 AllBinary 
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

type ABSystemWrapper struct {
}

var ABSystemWrapper_Instance *ABSystemWrapper 

func NewABSystemWrapper() *ABSystemWrapper {
javaObject := new(ABSystemWrapper)
 return JavaInit_NewABSystemWrapper(javaObject, javaObject) }
func JavaInit_NewABSystemWrapper(this *ABSystemWrapper, javaSelf any) *ABSystemWrapper {
ABSystemWrapper_EnsureInitialized()

    
    return this
}


func ABSystemWrapper_GetInstance() *ABSystemWrapper {
ABSystemWrapper_EnsureInitialized()

        return (*ABSystemWrapper_Instance_Access())
}


func (this *ABSystemWrapper) Arraycopy(src any, srcPos int, dest any, destPos int, length int) {
        reflect.Copy(reflect.ValueOf(dest).Slice(destPos, destPos + length), reflect.ValueOf(src).Slice(srcPos, srcPos + length))
}


func (this *ABSystemWrapper) CurrentTimeMillis() int64 {
        return time.Now().UnixMilli()
}


var ABSystemWrapper_classInit JavaClassInit
func ABSystemWrapper_EnsureInitialized() {
ABSystemWrapper_classInit.Ensure(func() {
ABSystemWrapper_Instance = NewABSystemWrapper()
})
}
func ABSystemWrapper_Instance_Access() **ABSystemWrapper { ABSystemWrapper_EnsureInitialized(); return &ABSystemWrapper_Instance }
