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

type VectorUtil struct {
}

var VectorUtil_Instance *VectorUtil 

func NewVectorUtil() *VectorUtil {
javaObject := new(VectorUtil)
 return JavaInit_NewVectorUtil(javaObject, javaObject) }
func JavaInit_NewVectorUtil(this *VectorUtil, javaSelf any) *VectorUtil {
VectorUtil_EnsureInitialized()

    
    return this
}


func VectorUtil_GetInstance() *VectorUtil {
VectorUtil_EnsureInitialized()

        return (*VectorUtil_Instance_Access())
}


func (this *VectorUtil) GetSize(anyType any) int {
        var vector IVector = func() IVector { value := any(anyType); if value == nil { var zero IVector; return zero }; return value.(IVector) }(); _ = vector
        return vector.Size()
}


func (this *VectorUtil) ElementAt(anyType any, index int) any {
        var vector IVector = func() IVector { value := any(anyType); if value == nil { var zero IVector; return zero }; return value.(IVector) }(); _ = vector
        return vector.ElementAt(index)
}


var VectorUtil_classInit JavaClassInit
func VectorUtil_EnsureInitialized() {
VectorUtil_classInit.Ensure(func() {
VectorUtil_Instance = NewVectorUtil()
})
}
func VectorUtil_Instance_Access() **VectorUtil { VectorUtil_EnsureInitialized(); return &VectorUtil_Instance }
