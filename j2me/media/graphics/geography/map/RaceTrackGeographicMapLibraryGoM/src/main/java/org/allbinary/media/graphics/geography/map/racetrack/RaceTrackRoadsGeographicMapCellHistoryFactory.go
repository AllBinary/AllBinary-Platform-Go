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

type RaceTrackRoadsGeographicMapCellHistoryFactory struct {
}

var RaceTrackRoadsGeographicMapCellHistoryFactory_GeographicMapCellHistory *GeographicMapCellHistory 


func NewRaceTrackRoadsGeographicMapCellHistoryFactory() *RaceTrackRoadsGeographicMapCellHistoryFactory {
javaObject := new(RaceTrackRoadsGeographicMapCellHistoryFactory)
 return JavaInit_NewRaceTrackRoadsGeographicMapCellHistoryFactory(javaObject, javaObject) }
func JavaInit_NewRaceTrackRoadsGeographicMapCellHistoryFactory(this *RaceTrackRoadsGeographicMapCellHistoryFactory, javaSelf any) *RaceTrackRoadsGeographicMapCellHistoryFactory {
RaceTrackRoadsGeographicMapCellHistoryFactory_EnsureInitialized()

    
    return this
}


func RaceTrackRoadsGeographicMapCellHistoryFactory_GetInstance() *GeographicMapCellHistory {
RaceTrackRoadsGeographicMapCellHistoryFactory_EnsureInitialized()

        return (*RaceTrackRoadsGeographicMapCellHistoryFactory_GeographicMapCellHistory_Access())
}

var RaceTrackRoadsGeographicMapCellHistoryFactory_classInit JavaClassInit
func RaceTrackRoadsGeographicMapCellHistoryFactory_EnsureInitialized() {
RaceTrackRoadsGeographicMapCellHistoryFactory_classInit.Ensure(func() {
RaceTrackRoadsGeographicMapCellHistoryFactory_GeographicMapCellHistory = NewGeographicMapCellHistory()
})
}
func RaceTrackRoadsGeographicMapCellHistoryFactory_GeographicMapCellHistory_Access() **GeographicMapCellHistory { RaceTrackRoadsGeographicMapCellHistoryFactory_EnsureInitialized(); return &RaceTrackRoadsGeographicMapCellHistoryFactory_GeographicMapCellHistory }
