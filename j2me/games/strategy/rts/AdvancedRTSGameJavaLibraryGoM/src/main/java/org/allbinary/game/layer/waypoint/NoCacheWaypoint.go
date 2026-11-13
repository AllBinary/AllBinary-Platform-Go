/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2006 AllBinary 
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

type NoCacheWaypoint struct {
    WaypointBase
    OwnerLayer PathFindingLayerInterface
}

// Implements BuildingEventListenerInterface


func (this *NoCacheWaypoint) initFields() {
    
}


func NewNoCacheWaypoint(ownerLayer PathFindingLayerInterface, sound ISound) *NoCacheWaypoint {
    this := &NoCacheWaypoint{}
        this.WaypointBase = *NewWaypointBase(sound)
        this.initFields()
        this.OwnerLayer = ownerLayer
    return this
}


// throws Exception
func (this *NoCacheWaypoint) SetAllBinaryGameLayerManager(allBinaryGameLayerManager IAllBinaryGameLayerManager) {
        this.WaypointBase.SetAllBinaryGameLayerManager(allBinaryGameLayerManager)
}


func (this *NoCacheWaypoint) ReleaseCachedPaths() {
}


// throws Exception
func (this *NoCacheWaypoint) GetPathsListFromCacheOnly(geographicMapCellPosition IGeographicMapCellPosition) IBasicArrayList {
        return BasicArrayListUtil_GetInstance().GetImmutableInstance()
}


// throws Exception
func (this *NoCacheWaypoint) GetPathsListRunnable(geographicMapCellPosition IGeographicMapCellPosition) IBasicArrayList {
        return this.CreatePaths(geographicMapCellPosition)
}


// throws Exception
func (this *NoCacheWaypoint) GetEndGeographicMapCellPosition(startGeographicMapCellPosition IGeographicMapCellPosition) IGeographicMapCellPosition {
        var endList IBasicArrayList = this.OwnerLayer.GetEndGeographicMapCellPositionList(); _ = endList
        var endGeographicMapCellPosition IGeographicMapCellPosition = func() IGeographicMapCellPosition { value := any(BasicArrayListUtil_GetInstance().GetRandom(endList)); if value == nil { var zero IGeographicMapCellPosition; return zero }; return value.(IGeographicMapCellPosition) }(); _ = endGeographicMapCellPosition
        if startGeographicMapCellPosition == endGeographicMapCellPosition {
            for index := int(endList.Size() - 1); index >= 0; index-- {
                endGeographicMapCellPosition = func() IGeographicMapCellPosition { value := any(endList.Get(index)); if value == nil { var zero IGeographicMapCellPosition; return zero }; return value.(IGeographicMapCellPosition) }()
                if startGeographicMapCellPosition != endGeographicMapCellPosition {
                    break
                }
            }
        }
        return endGeographicMapCellPosition
}


// throws Exception
func (this *NoCacheWaypoint) CreatePaths(startGeographicMapCellPosition IGeographicMapCellPosition) IBasicArrayList {
        var endGeographicMapCellPosition IGeographicMapCellPosition = this.GetEndGeographicMapCellPosition(startGeographicMapCellPosition); _ = endGeographicMapCellPosition
        if endGeographicMapCellPosition == nil {
            return BasicArrayListUtil_GetInstance().GetImmutableInstance()
        }
        if startGeographicMapCellPosition == endGeographicMapCellPosition {
            if this.OwnerLayer.ShouldHandleStartSameAsEnd() {
                return BasicArrayListUtil_GetInstance().GetImmutableInstance()
            } else {
                panic(errors.New(fmt.Sprint("Start should not be End: " + fmt.Sprint(endGeographicMapCellPosition))))
            }
        }
        var geographicMapCompositeInterface GeographicMapCompositeInterface = func() GeographicMapCompositeInterface { value := any(this.AllBinaryGameLayerManagerP); if value == nil { var zero GeographicMapCompositeInterface; return zero }; return value.(GeographicMapCompositeInterface) }(); _ = geographicMapCompositeInterface
        var geographicMapInterface IBasicGeographicMap = geographicMapCompositeInterface.GetGeographicMapInterface()[0]; _ = geographicMapInterface
        var raceTrackGeographicMap *RaceTrackGeographicMap = func() *RaceTrackGeographicMap { value := any(geographicMapInterface); if value == nil { var zero *RaceTrackGeographicMap; return zero }; return value.(*RaceTrackGeographicMap) }(); _ = raceTrackGeographicMap
        var raceTrackGeographicMapCellTypeFactory IGeographicMapCellTypeFactory = raceTrackGeographicMap.GetGeographicMapCellTypeFactory(); _ = raceTrackGeographicMapCellTypeFactory
        var customMapGenerator *CustomMapGenerator = func() *CustomMapGenerator { value := any(raceTrackGeographicMap.GetCustomMapGenerator()); if value == nil { var zero *CustomMapGenerator; return zero }; return value.(*CustomMapGenerator) }(); _ = customMapGenerator
        customMapGenerator.CopyMapIntoCustomMap()
        var customMapArray [][]int = customMapGenerator.GetCustomMapArray(); _ = customMapArray
        customMapArray[startGeographicMapCellPosition.GetRow()][startGeographicMapCellPosition.GetColumn()] = raceTrackGeographicMapCellTypeFactory.GetStartType()
        customMapArray[endGeographicMapCellPosition.GetRow()][endGeographicMapCellPosition.GetColumn()] = raceTrackGeographicMapCellTypeFactory.GetEndType()
        var pathFindingInfo *PathFindingInfo = PathFindingInfoFactory_GetInstance().GetInstancePathFindingInfo(raceTrackGeographicMap, customMapArray); _ = pathFindingInfo
        var list IBasicArrayList = PathGenerator_GetInstance().GetInstanceNoCache(geographicMapInterface, pathFindingInfo, 2); _ = list
        if list.Size() < 1 {
            panic(errors.New(fmt.Sprint("Path may have been cleared by clearing caching")))
        }
        return list
}


func (this *NoCacheWaypoint) OnEvent(eventObject IAllBinaryEventObject) {
        ForcedLogUtil_Log(EventStrings_GetInstance().PERFORMANCE_MESSAGE, this)
}


// throws Exception
func (this *NoCacheWaypoint) OnBuildingEvent(event *RTSLayerEvent) {
}


func (this *NoCacheWaypoint) Reset() {
        this.GetConnectedWaypointList().Clear()
}


// throws Exception
func (this *NoCacheWaypoint) Visit(unitLayer PathFindingLayerInterface) {
        if unitLayer.GetGroupInterface()[0] != this.OwnerLayer.GetGroupInterface()[0] {
            return
        }
        var size int = this.GetConnectedWaypointList().Size(); _ = size
        if size > 0 {
            var unitWaypointBehavior IUnitWaypointBehavior = func() IUnitWaypointBehavior { value := any(unitLayer.GetWaypointBehavior()); if value == nil { var zero IUnitWaypointBehavior; return zero }; return value.(IUnitWaypointBehavior) }(); _ = unitWaypointBehavior
            for this.GetConnectedWaypointList().Size() > 0 {
                var rtsLayer ICollidableDestroyableDamageableLayer = func() ICollidableDestroyableDamageableLayer { value := any(this.GetConnectedWaypointList().Get(0)); if value == nil { var zero ICollidableDestroyableDamageableLayer; return zero }; return value.(ICollidableDestroyableDamageableLayer) }(); _ = rtsLayer
                if rtsLayer.IsDestroyed() {
                    this.GetConnectedWaypointList().Remove(rtsLayer)
                } else {
                    unitLayer.HandleCost(this.OwnerLayer)
                    unitWaypointBehavior.InsertWaypoint(0, rtsLayer)
                    break
                }
            }
        }
}

