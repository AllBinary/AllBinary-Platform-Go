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

type AbPathUtil struct {
    NO_ABPATH IAbPath
}

var AbPathUtil_Instance *AbPathUtil 

func (this *AbPathUtil) initFields() {
    this.NO_ABPATH = AbPath_CreateAbPath()
}

func NewAbPathUtil() *AbPathUtil {
javaObject := new(AbPathUtil)
 return JavaInit_NewAbPathUtil(javaObject, javaObject) }
func JavaInit_NewAbPathUtil(this *AbPathUtil, javaSelf any) *AbPathUtil {
AbPathUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func AbPathUtil_GetInstance() *AbPathUtil {
AbPathUtil_EnsureInitialized()

        return (*AbPathUtil_Instance_Access())
}


var AbPathUtil_classInit JavaClassInit
func AbPathUtil_EnsureInitialized() {
AbPathUtil_classInit.Ensure(func() {
AbPathUtil_Instance = NewAbPathUtil()
})
}
func AbPathUtil_Instance_Access() **AbPathUtil { AbPathUtil_EnsureInitialized(); return &AbPathUtil_Instance }
