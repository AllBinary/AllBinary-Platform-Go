/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type PlatformAssetManager struct {
}

var PlatformAssetManager_Instance *PlatformAssetManager 

func NewPlatformAssetManager() *PlatformAssetManager {
javaObject := new(PlatformAssetManager)
 return JavaInit_NewPlatformAssetManager(javaObject, javaObject) }
func JavaInit_NewPlatformAssetManager(this *PlatformAssetManager, javaSelf any) *PlatformAssetManager {
PlatformAssetManager_EnsureInitialized()

    
    return this
}


func PlatformAssetManager_GetInstance() *PlatformAssetManager {
PlatformAssetManager_EnsureInitialized()

        return (*PlatformAssetManager_Instance_Access())
}


// throws Exception
func (this *PlatformAssetManager) GetResourceAsStream(resource string) IInputStream {
        var resourceUtil *ResourceUtil = ResourceUtil_GetInstance(); _ = resourceUtil
        var inputStream IInputStream = resourceUtil.GetResourceAsStream(resource); _ = inputStream
        return inputStream
}


var PlatformAssetManager_classInit JavaClassInit
func PlatformAssetManager_EnsureInitialized() {
PlatformAssetManager_classInit.Ensure(func() {
PlatformAssetManager_Instance = NewPlatformAssetManager()
})
}
func PlatformAssetManager_Instance_Access() **PlatformAssetManager { PlatformAssetManager_EnsureInitialized(); return &PlatformAssetManager_Instance }
