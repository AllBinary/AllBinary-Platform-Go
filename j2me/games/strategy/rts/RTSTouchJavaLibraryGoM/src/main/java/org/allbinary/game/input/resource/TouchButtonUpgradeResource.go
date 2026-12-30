/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2007 AllBinary 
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

type TouchButtonUpgradeResource struct {
    TouchButtonResource
}

var TouchButtonUpgradeResource_Instance ITouchButtonResource 


func TouchButtonUpgradeResource_GetInstance() ITouchButtonResource {
TouchButtonUpgradeResource_EnsureInitialized()

        return (*TouchButtonUpgradeResource_Instance_Access())
}


func NewTouchButtonUpgradeResource() *TouchButtonUpgradeResource {
javaObject := new(TouchButtonUpgradeResource)
 return JavaInit_NewTouchButtonUpgradeResource(javaObject, javaObject) }
func JavaInit_NewTouchButtonUpgradeResource(this *TouchButtonUpgradeResource, javaSelf any) *TouchButtonUpgradeResource {
TouchButtonUpgradeResource_EnsureInitialized()

    
        JavaInit_NewTouchButtonResource(&this.TouchButtonResource, javaSelf, "/touch_button_upgrade_64_by_64.png", "/touch_button_upgrade_hint_64_by_64.png")
    return this
}

var TouchButtonUpgradeResource_classInit JavaClassInit
func TouchButtonUpgradeResource_EnsureInitialized() {
TouchButtonUpgradeResource_classInit.Ensure(func() {
TouchButtonUpgradeResource_Instance = NewTouchButtonUpgradeResource()
})
}
func TouchButtonUpgradeResource_Instance_Access() *ITouchButtonResource { TouchButtonUpgradeResource_EnsureInitialized(); return &TouchButtonUpgradeResource_Instance }
