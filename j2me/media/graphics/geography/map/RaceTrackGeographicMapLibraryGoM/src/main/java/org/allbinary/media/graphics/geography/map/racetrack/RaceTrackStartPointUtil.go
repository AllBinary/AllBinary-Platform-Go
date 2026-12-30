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

type RaceTrackStartPointUtil struct {
}


func NewRaceTrackStartPointUtil() *RaceTrackStartPointUtil {
javaObject := new(RaceTrackStartPointUtil)
 return JavaInit_NewRaceTrackStartPointUtil(javaObject, javaObject) }
func JavaInit_NewRaceTrackStartPointUtil(this *RaceTrackStartPointUtil, javaSelf any) *RaceTrackStartPointUtil {
    
    return this
}


// throws Exception
func RaceTrackStartPointUtil_Get(geographicMapInterface IBasicGeographicMap, pathFindingInfo *PathFindingInfo, index int) IGPoint {
geographicMapInterface = JavaDesktopDynamic(geographicMapInterface)

        var list IBasicArrayList = pathFindingInfo.GetStartPathFindingNodeList(); _ = list
        var startPathFindingNode IPathFindingNode = func() IPathFindingNode { value := any(list.Get(index)); if value == nil { var zero IPathFindingNode; return zero }; return value.(IPathFindingNode) }(); _ = startPathFindingNode
        var geographicMapCellPosition IGeographicMapCellPosition = startPathFindingNode.PathFindingNode_().GeographicMapCellPosition; _ = geographicMapCellPosition
        var point IGPoint = geographicMapCellPosition.GetPoint(); _ = point
        return PointFactory_GetInstance().CreateXY(point.GetX(), point.GetY() + geographicMapInterface.GetAllBinaryTiledLayer().GetHalfCellHeight())
}
