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

type PartInterfaceUtil struct {
}

var PartInterfaceUtil_SINGLETON []PartInterface 

func NewPartInterfaceUtil() *PartInterfaceUtil {
javaObject := new(PartInterfaceUtil)
 return JavaInit_NewPartInterfaceUtil(javaObject, javaObject) }
func JavaInit_NewPartInterfaceUtil(this *PartInterfaceUtil, javaSelf any) *PartInterfaceUtil {
PartInterfaceUtil_EnsureInitialized()

    
    return this
}


func PartInterfaceUtil_GetZeroArray() []PartInterface {
PartInterfaceUtil_EnsureInitialized()

        return (*PartInterfaceUtil_SINGLETON_Access())
}

var PartInterfaceUtil_classInit JavaClassInit
func PartInterfaceUtil_EnsureInitialized() {
PartInterfaceUtil_classInit.Ensure(func() {
PartInterfaceUtil_SINGLETON = make([]PartInterface, 0)
})
}
func PartInterfaceUtil_SINGLETON_Access() *[]PartInterface { PartInterfaceUtil_EnsureInitialized(); return &PartInterfaceUtil_SINGLETON }
