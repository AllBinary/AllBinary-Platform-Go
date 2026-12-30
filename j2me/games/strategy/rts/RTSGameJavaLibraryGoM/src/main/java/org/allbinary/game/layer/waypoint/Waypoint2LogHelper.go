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

type Waypoint2LogHelper struct {
}

// The Java class Waypoint2LogHelper has subclasses so its variables are this interface
type IWaypoint2LogHelper interface {
    Waypoint2LogHelper_() *Waypoint2LogHelper
    InitRange(associatedAdvancedRTSGameLayer PathFindingLayerInterface, closeRange int, sensorRange int)
    ProcessPossibleTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int, isShorterThanCurrentTargetDistance bool, isCurrentTargetDestroyed bool)
    ProcessSetTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int)
    ProcessPossibleTargetCloser(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int)
    SetTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int)
    SetTargetPath(associatedAdvancedRTSGameLayer PathFindingLayerInterface)
    SetTargetPathIgnoreNewPath(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase)
    ProcessWaypoint(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, targetLayer PathFindingLayerInterface, size int)
    ProcessWaypointTracked(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase)
    ProcessWaypointTrackedVisit(associatedAdvancedRTSGameLayer PathFindingLayerInterface, geographicMapCellPosition IGeographicMapCellPosition)
    ProcessWaypointTrackedWithoutProgress(associatedAdvancedRTSGameLayer PathFindingLayerInterface, reason string)
    Wander(associatedAdvancedRTSGameLayer PathFindingLayerInterface)
    TargetDestroyed(associatedAdvancedRTSGameLayer PathFindingLayerInterface)
    ProcessTargeting(associatedAdvancedRTSGameLayer PathFindingLayerInterface, dx int, dy int)
    ProcessTargetingNonWayPoint(associatedAdvancedRTSGameLayer PathFindingLayerInterface, dx int, dy int)
    RemoveWaypoint(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, waypointLayer PathFindingLayerInterface, reason string)
    RemoveWaypointList(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, list IBasicArrayList)
    RemoveWaypointClear(associatedAdvancedRTSGameLayer PathFindingLayerInterface)
    ClearTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface)
    AddWaypointFromUser(associatedAdvancedRTSGameLayer PathFindingLayerInterface, advancedRTSGameLayer PathFindingLayerInterface)
    TargetMovedSoRetarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface)
}

func (this *Waypoint2LogHelper) Waypoint2LogHelper_() *Waypoint2LogHelper {
    return this
}

var Waypoint2LogHelper_Instance IWaypoint2LogHelper 

func NewWaypoint2LogHelper() *Waypoint2LogHelper {
javaObject := new(Waypoint2LogHelper)
 return JavaInit_NewWaypoint2LogHelper(javaObject, javaObject) }
func JavaInit_NewWaypoint2LogHelper(this *Waypoint2LogHelper, javaSelf any) *Waypoint2LogHelper {
Waypoint2LogHelper_EnsureInitialized()

    
    return this
}


func Waypoint2LogHelper_GetInstance() IWaypoint2LogHelper {
Waypoint2LogHelper_EnsureInitialized()

        return (*Waypoint2LogHelper_Instance_Access())
}


func (this *Waypoint2LogHelper) InitRange(associatedAdvancedRTSGameLayer PathFindingLayerInterface, closeRange int, sensorRange int) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) ProcessPossibleTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int, isShorterThanCurrentTargetDistance bool, isCurrentTargetDestroyed bool) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

layerInterface = JavaDesktopDynamic(layerInterface)

}


func (this *Waypoint2LogHelper) ProcessSetTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

layerInterface = JavaDesktopDynamic(layerInterface)

}


func (this *Waypoint2LogHelper) ProcessPossibleTargetCloser(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

layerInterface = JavaDesktopDynamic(layerInterface)

}


func (this *Waypoint2LogHelper) SetTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, layerInterface PathFindingLayerInterface, anotherTargetDistance int) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

layerInterface = JavaDesktopDynamic(layerInterface)

}


func (this *Waypoint2LogHelper) SetTargetPath(associatedAdvancedRTSGameLayer PathFindingLayerInterface) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) SetTargetPathIgnoreNewPath(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

}


func (this *Waypoint2LogHelper) ProcessWaypoint(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, targetLayer PathFindingLayerInterface, size int) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

targetLayer = JavaDesktopDynamic(targetLayer)

}


func (this *Waypoint2LogHelper) ProcessWaypointTracked(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

}


func (this *Waypoint2LogHelper) ProcessWaypointTrackedVisit(associatedAdvancedRTSGameLayer PathFindingLayerInterface, geographicMapCellPosition IGeographicMapCellPosition) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

geographicMapCellPosition = JavaDesktopDynamic(geographicMapCellPosition)

}


func (this *Waypoint2LogHelper) ProcessWaypointTrackedWithoutProgress(associatedAdvancedRTSGameLayer PathFindingLayerInterface, reason string) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) Wander(associatedAdvancedRTSGameLayer PathFindingLayerInterface) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) TargetDestroyed(associatedAdvancedRTSGameLayer PathFindingLayerInterface) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) ProcessTargeting(associatedAdvancedRTSGameLayer PathFindingLayerInterface, dx int, dy int) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) ProcessTargetingNonWayPoint(associatedAdvancedRTSGameLayer PathFindingLayerInterface, dx int, dy int) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) RemoveWaypoint(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, waypointLayer PathFindingLayerInterface, reason string) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

waypointLayer = JavaDesktopDynamic(waypointLayer)

}


func (this *Waypoint2LogHelper) RemoveWaypointList(associatedAdvancedRTSGameLayer PathFindingLayerInterface, unitWaypointBehavior2 IWaypointBehaviorBase, list IBasicArrayList) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

unitWaypointBehavior2 = JavaDesktopDynamic(unitWaypointBehavior2)

list = JavaDesktopDynamic(list)

}


func (this *Waypoint2LogHelper) RemoveWaypointClear(associatedAdvancedRTSGameLayer PathFindingLayerInterface) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) ClearTarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) AddWaypointFromUser(associatedAdvancedRTSGameLayer PathFindingLayerInterface, advancedRTSGameLayer PathFindingLayerInterface) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

advancedRTSGameLayer = JavaDesktopDynamic(advancedRTSGameLayer)

}


func (this *Waypoint2LogHelper) TargetMovedSoRetarget(associatedAdvancedRTSGameLayer PathFindingLayerInterface) {
associatedAdvancedRTSGameLayer = JavaDesktopDynamic(associatedAdvancedRTSGameLayer)

}

var Waypoint2LogHelper_classInit JavaClassInit
func Waypoint2LogHelper_EnsureInitialized() {
Waypoint2LogHelper_classInit.Ensure(func() {
Waypoint2LogHelper_Instance = NewWaypoint2LogHelper()
})
}
func Waypoint2LogHelper_Instance_Access() *IWaypoint2LogHelper { Waypoint2LogHelper_EnsureInitialized(); return &Waypoint2LogHelper_Instance }
