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

type GeographicMapCellPositionBaseFactory struct {
javaDesktopSelf any

}

// The Java class GeographicMapCellPositionBaseFactory has subclasses so its variables are this interface
type IGeographicMapCellPositionBaseFactory interface {
    GeographicMapCellPositionBaseFactory_() *GeographicMapCellPositionBaseFactory
    GetInstance(geographicMapInterface IBasicGeographicMap) IBasicGeographicMapCellPositionFactory
}

func (this *GeographicMapCellPositionBaseFactory) GeographicMapCellPositionBaseFactory_() *GeographicMapCellPositionBaseFactory {
    return this
}


func NewGeographicMapCellPositionBaseFactory() *GeographicMapCellPositionBaseFactory {
javaObject := new(GeographicMapCellPositionBaseFactory)
 return JavaInit_NewGeographicMapCellPositionBaseFactory(javaObject, javaObject) }
func JavaInit_NewGeographicMapCellPositionBaseFactory(this *GeographicMapCellPositionBaseFactory, javaSelf any) *GeographicMapCellPositionBaseFactory {
this.javaDesktopSelf = javaSelf

    
    return this
}


// throws Exception
func (this *GeographicMapCellPositionBaseFactory) GetInstance(geographicMapInterface IBasicGeographicMap) IBasicGeographicMapCellPositionFactory {
geographicMapInterface = JavaDesktopDynamic(geographicMapInterface)

        return NewBasicGeographicMapCellPositionFactory(geographicMapInterface)
}

func (this *GeographicMapCellPositionBaseFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *GeographicMapCellPositionBaseFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
