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

type WaypointRunnableLogHelper struct {
}

// The Java class WaypointRunnableLogHelper has subclasses so its variables are this interface
type IWaypointRunnableLogHelper interface {
    WaypointRunnableLogHelper_() *WaypointRunnableLogHelper
    Start(pathFindingLayerInterface PathFindingLayerInterface)
    End(pathFindingLayerInterface PathFindingLayerInterface)
}

func (this *WaypointRunnableLogHelper) WaypointRunnableLogHelper_() *WaypointRunnableLogHelper {
    return this
}

var WaypointRunnableLogHelper_Instance IWaypointRunnableLogHelper 

func NewWaypointRunnableLogHelper() *WaypointRunnableLogHelper {
javaObject := new(WaypointRunnableLogHelper)
 return JavaInit_NewWaypointRunnableLogHelper(javaObject, javaObject) }
func JavaInit_NewWaypointRunnableLogHelper(this *WaypointRunnableLogHelper, javaSelf any) *WaypointRunnableLogHelper {
WaypointRunnableLogHelper_EnsureInitialized()

    
    return this
}


func WaypointRunnableLogHelper_GetInstance() IWaypointRunnableLogHelper {
WaypointRunnableLogHelper_EnsureInitialized()

        return (*WaypointRunnableLogHelper_Instance_Access())
}


func (this *WaypointRunnableLogHelper) Start(pathFindingLayerInterface PathFindingLayerInterface) {
pathFindingLayerInterface = JavaDesktopDynamic(pathFindingLayerInterface)

}


func (this *WaypointRunnableLogHelper) End(pathFindingLayerInterface PathFindingLayerInterface) {
pathFindingLayerInterface = JavaDesktopDynamic(pathFindingLayerInterface)

}

var WaypointRunnableLogHelper_classInit JavaClassInit
func WaypointRunnableLogHelper_EnsureInitialized() {
WaypointRunnableLogHelper_classInit.Ensure(func() {
WaypointRunnableLogHelper_Instance = NewWaypointRunnableLogHelper()
})
}
func WaypointRunnableLogHelper_Instance_Access() *IWaypointRunnableLogHelper { WaypointRunnableLogHelper_EnsureInitialized(); return &WaypointRunnableLogHelper_Instance }
