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

type MultiGeographicMapBehavior struct {
}


func NewMultiGeographicMapBehavior() *MultiGeographicMapBehavior {
javaObject := new(MultiGeographicMapBehavior)
 return JavaInit_NewMultiGeographicMapBehavior(javaObject, javaObject) }
func JavaInit_NewMultiGeographicMapBehavior(this *MultiGeographicMapBehavior, javaSelf any) *MultiGeographicMapBehavior {
    
    return this
}


// throws Exception
func (this *MultiGeographicMapBehavior) GetCellTypeAt(geographicMapInterfaceArray []IBasicGeographicMap, geographicMapCellTypeArray []IGeographicMapCellType, geographicMapCellPosition IGeographicMapCellPosition) []IGeographicMapCellType {
geographicMapCellPosition = JavaDesktopDynamic(geographicMapCellPosition)

        var size int = len(geographicMapInterfaceArray); _ = size
        var cellType IGeographicMapCellType = (*GeographicMapCellType_NULL_GEOGRAPHIC_MAP_CELL_TYPE_Access()); _ = cellType
        for index := int(size); Java_PreDecrement(&index) >= 0;  {
            cellType = geographicMapInterfaceArray[index].GetCellTypeAt(geographicMapCellPosition)
            geographicMapCellTypeArray[index] = cellType
        }
        return geographicMapCellTypeArray
}
