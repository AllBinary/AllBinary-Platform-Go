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

type PointsDomUtil struct {
    LINES string
    POINTONE string
    POINTTWO string
    ROTATEDPOINTONE string
    ROTATEDPOINTTWO string
    LINE string
}

var PointsDomUtil_Instance *PointsDomUtil = NewPointsDomUtil()

func (this *PointsDomUtil) initFields() {
    this.LINES = "lines"
    this.POINTONE = "pointOne"
    this.POINTTWO = "pointTwo"
    this.ROTATEDPOINTONE = "rotatedPointOne"
    this.ROTATEDPOINTTWO = "rotatedPointTwo"
    this.LINE = "line"
}

func NewPointsDomUtil() *PointsDomUtil {
    this := &PointsDomUtil{}
    this.initFields()
    return this
}


func PointsDomUtil_GetInstance() *PointsDomUtil {
        return PointsDomUtil_Instance
}


// throws Exception
func (this *PointsDomUtil) ToDom(canvasDom *CanvasDom, pointVector IBasicArrayList) *Node {
        var tempPointVector IBasicArrayList = PointsUtil_GetInstance().DoTransforms(pointVector, float64(canvasDom.GetAngle()), PointFactory_GetInstance().CreateXY(canvasDom.GetDimension().GetWidth(), canvasDom.GetDimension().GetHeight())); _ = tempPointVector
        var document *Document = WorkAreaJPanel_GetDocument(); _ = document
        var linesNode *Node = func() *Node { value := any(document.CreateElement(this.LINES)); if value == nil { var zero *Node; return zero }; return value.(*Node) }(); _ = linesNode
        var size2 int = tempPointVector.Size(); _ = size2
        var size int = pointVector.Size(); _ = size
        var firstPoint IGPoint = nil; _ = firstPoint
        var rotatedFirstPoint IGPoint = nil; _ = rotatedFirstPoint
        var index int = 0; _ = index
        if index < size && index < size2 {
            rotatedFirstPoint = func() IGPoint { value := any(tempPointVector.Get(index)); if value == nil { var zero IGPoint; return zero }; return value.(IGPoint) }()
            firstPoint = func() IGPoint { value := any(pointVector.Get(index)); if value == nil { var zero IGPoint; return zero }; return value.(IGPoint) }()
            index++
        }
        for index < size && index < size2 {
            var lineNode *Node = func() *Node { value := any(document.CreateElement(this.LINE)); if value == nil { var zero *Node; return zero }; return value.(*Node) }(); _ = lineNode
            var rotatedSecondPoint IGPoint = func() IGPoint { value := any(tempPointVector.Get(index)); if value == nil { var zero IGPoint; return zero }; return value.(IGPoint) }(); _ = rotatedSecondPoint
            var secondPoint IGPoint = func() IGPoint { value := any(pointVector.Get(index)); if value == nil { var zero IGPoint; return zero }; return value.(IGPoint) }(); _ = secondPoint
            var pointOneNode *Node = this.GetPointNode(firstPoint, this.POINTONE); _ = pointOneNode
            var pointTwoNode *Node = this.GetPointNode(secondPoint, this.POINTTWO); _ = pointTwoNode
            var rotatedPointOneNode *Node = this.GetPointNode(rotatedFirstPoint, this.ROTATEDPOINTONE); _ = rotatedPointOneNode
            var rotatedPointTwoNode *Node = this.GetPointNode(rotatedSecondPoint, this.ROTATEDPOINTTWO); _ = rotatedPointTwoNode
            lineNode.AppendChild(pointOneNode)
            lineNode.AppendChild(pointTwoNode)
            lineNode.AppendChild(rotatedPointOneNode)
            lineNode.AppendChild(rotatedPointTwoNode)
            firstPoint = secondPoint
            rotatedFirstPoint = rotatedSecondPoint
            linesNode.AppendChild(lineNode)
            index++
        }
        return linesNode
}


func (this *PointsDomUtil) GetPointNode(point IGPoint, pointName string) *Node {
        var document *Document = WorkAreaJPanel_GetDocument(); _ = document
        var pointNode *Node = func() *Node { value := any(document.CreateElement(pointName)); if value == nil { var zero *Node; return zero }; return value.(*Node) }(); _ = pointNode
        var xNode *Node = func() *Node { value := any(document.CreateElement(PositionStrings_GetInstance().X)); if value == nil { var zero *Node; return zero }; return value.(*Node) }(); _ = xNode
        var xTextNode *Node = func() *Node { value := any(document.CreateTextNode(fmt.Sprint(point.GetX()))); if value == nil { var zero *Node; return zero }; return value.(*Node) }(); _ = xTextNode
        xNode.AppendChild(xTextNode)
        var yNode *Node = func() *Node { value := any(document.CreateElement(PositionStrings_GetInstance().Y)); if value == nil { var zero *Node; return zero }; return value.(*Node) }(); _ = yNode
        var yTextNode *Node = func() *Node { value := any(document.CreateTextNode(fmt.Sprint(point.GetY()))); if value == nil { var zero *Node; return zero }; return value.(*Node) }(); _ = yTextNode
        yNode.AppendChild(yTextNode)
        pointNode.AppendChild(xNode)
        pointNode.AppendChild(yNode)
        return pointNode
}

