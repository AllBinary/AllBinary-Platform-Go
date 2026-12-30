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

type NoHardwareComponent struct {
}

// Implements HardwareComponentInterface

var NoHardwareComponent_Instance *NoHardwareComponent 

func NewNoHardwareComponent() *NoHardwareComponent {
javaObject := new(NoHardwareComponent)
 return JavaInit_NewNoHardwareComponent(javaObject, javaObject) }
func JavaInit_NewNoHardwareComponent(this *NoHardwareComponent, javaSelf any) *NoHardwareComponent {
NoHardwareComponent_EnsureInitialized()

    
    return this
}


func NoHardwareComponent_GetInstance() *NoHardwareComponent {
NoHardwareComponent_EnsureInitialized()

        return (*NoHardwareComponent_Instance_Access())
}


func (this *NoHardwareComponent) CompareTo(componentInterface HardwareComponentInterface) bool {
componentInterface = JavaDesktopDynamic(componentInterface)

        if Java_SameObject(this, componentInterface) {
            return true
        }
        return false
}


func (this *NoHardwareComponent) ToString() string {
        return StringUtil_GetInstance().NULL_STRING
}

func (this *NoHardwareComponent) String() string {
    return this.ToString()
}


var NoHardwareComponent_classInit JavaClassInit
func NoHardwareComponent_EnsureInitialized() {
NoHardwareComponent_classInit.Ensure(func() {
NoHardwareComponent_Instance = NewNoHardwareComponent()
})
}
func NoHardwareComponent_Instance_Access() **NoHardwareComponent { NoHardwareComponent_EnsureInitialized(); return &NoHardwareComponent_Instance }
