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

type PathFindingNode struct {
    Parent any
    GeographicMapCellPosition IGeographicMapCellPosition
}

// The Java class PathFindingNode has subclasses so its variables are this interface
type IPathFindingNode interface {
    PathFindingNode_() *PathFindingNode
    GetParentP() IPathFindingNode
    SetGeographicMapCellPositionP(geographicMapCellPosition IGeographicMapCellPosition)
    ToString() string
}

func (this *PathFindingNode) PathFindingNode_() *PathFindingNode {
    return this
}


func (this *PathFindingNode) initFields() {
    this.Parent = NullUtil_GetInstance().NULL_OBJECT
    this.GeographicMapCellPosition = (*SimpleGeographicMapCellPositionFactory_NULL_GEOGRAPHIC_MAP_CELL_POSITION_Access())
}


func NewPathFindingNode(parent any, geographicMapCellPosition IGeographicMapCellPosition) *PathFindingNode {
geographicMapCellPosition = JavaDesktopDynamic(geographicMapCellPosition)

javaObject := new(PathFindingNode)
 return JavaInit_NewPathFindingNode(javaObject, javaObject, parent, geographicMapCellPosition) }
func JavaInit_NewPathFindingNode(this *PathFindingNode, javaSelf any, parent any, geographicMapCellPosition IGeographicMapCellPosition) *PathFindingNode {
geographicMapCellPosition = JavaDesktopDynamic(geographicMapCellPosition)

    
    this.initFields()
        this.Parent = parent
        this.SetGeographicMapCellPositionP(geographicMapCellPosition)
        if this.GeographicMapCellPosition == (*SimpleGeographicMapCellPositionFactory_NULL_GEOGRAPHIC_MAP_CELL_POSITION_Access()) {
            panic(errors.New(JavaDesktopString("No GeographicMapCellPosition")))
        }
    return this
}


func (this *PathFindingNode) GetParentP() IPathFindingNode {
        return func() IPathFindingNode { value := any(this.Parent); if value == nil { var zero IPathFindingNode; return zero }; return value.(IPathFindingNode) }()
}


func (this *PathFindingNode) SetGeographicMapCellPositionP(geographicMapCellPosition IGeographicMapCellPosition) {
geographicMapCellPosition = JavaDesktopDynamic(geographicMapCellPosition)

        this.GeographicMapCellPosition = geographicMapCellPosition
}


func (this *PathFindingNode) ToString() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(Java_ClassName(reflect.TypeOf(this)))
        stringBuffer.Append(CommonLabels_GetInstance().COLON_SEP)
        stringBuffer.Append(" Path: ")
        stringBuffer.Append(JavaDesktopString(this.GeographicMapCellPosition))
        var pathFindingNode IPathFindingNode = this.GetParentP(); _ = pathFindingNode
        for pathFindingNode != nil {
            stringBuffer.Append(JavaDesktopString(pathFindingNode.PathFindingNode_().GeographicMapCellPosition))
            stringBuffer.Append(CommonSeps_GetInstance().SPACE)
            pathFindingNode = pathFindingNode.GetParentP()
        }
        return JavaDesktopString(stringBuffer)
}

func (this *PathFindingNode) String() string {
    return this.ToString()
}
