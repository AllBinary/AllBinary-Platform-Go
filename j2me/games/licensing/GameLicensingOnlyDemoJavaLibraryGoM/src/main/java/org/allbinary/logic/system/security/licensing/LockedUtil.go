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

type LockedUtil struct {
}

// Implements LockedUtilInterface

var LockedUtil_Instance *LockedUtil 

func NewLockedUtil() *LockedUtil {
javaObject := new(LockedUtil)
 return JavaInit_NewLockedUtil(javaObject, javaObject) }
func JavaInit_NewLockedUtil(this *LockedUtil, javaSelf any) *LockedUtil {
LockedUtil_EnsureInitialized()

    
    return this
}


func LockedUtil_GetInstance() *LockedUtil {
LockedUtil_EnsureInitialized()

        return (*LockedUtil_Instance_Access())
}


func (this *LockedUtil) IsLocked() bool {
        return true
}


func (this *LockedUtil) IsLockedFeature(lockableFeatrue *LockableFeature) bool {
        return true
}

var LockedUtil_classInit JavaClassInit
func LockedUtil_EnsureInitialized() {
LockedUtil_classInit.Ensure(func() {
LockedUtil_Instance = NewLockedUtil()
})
}
func LockedUtil_Instance_Access() **LockedUtil { LockedUtil_EnsureInitialized(); return &LockedUtil_Instance }
