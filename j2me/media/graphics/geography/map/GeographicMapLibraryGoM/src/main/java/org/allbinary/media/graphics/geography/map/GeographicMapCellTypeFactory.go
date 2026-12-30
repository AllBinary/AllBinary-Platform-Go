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

type GeographicMapCellTypeFactory struct {
javaDesktopSelf any

    LogUtil *LogUtil
    GeographicMapCellTypeArray []IGeographicMapCellType
}

// The Java class GeographicMapCellTypeFactory has subclasses so its variables are this interface
type IGeographicMapCellTypeFactory interface {
    GeographicMapCellTypeFactory_() *GeographicMapCellTypeFactory
    ResolveType(type_ int) IGeographicMapCellType
    Get(type_ int) IGeographicMapCellType
    GetGeographicMapCellTypeArray() []IGeographicMapCellType
    GetStartType() int
    GetEndType() int
    GetEmptyType() int
    IsPath(cellType IGeographicMapCellType) bool
}

func (this *GeographicMapCellTypeFactory) GeographicMapCellTypeFactory_() *GeographicMapCellTypeFactory {
    return this
}

var GeographicMapCellTypeFactory_Instance IGeographicMapCellTypeFactory 

func (this *GeographicMapCellTypeFactory) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.GeographicMapCellTypeArray = make([]IGeographicMapCellType, 512)
}

func NewGeographicMapCellTypeFactory() *GeographicMapCellTypeFactory {
javaObject := new(GeographicMapCellTypeFactory)
 return JavaInit_NewGeographicMapCellTypeFactory(javaObject, javaObject) }
func JavaInit_NewGeographicMapCellTypeFactory(this *GeographicMapCellTypeFactory, javaSelf any) *GeographicMapCellTypeFactory {
this.javaDesktopSelf = javaSelf

GeographicMapCellTypeFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func GeographicMapCellTypeFactory_GetInstance() IGeographicMapCellTypeFactory {
GeographicMapCellTypeFactory_EnsureInitialized()

        return (*GeographicMapCellTypeFactory_Instance_Access())
}


func GeographicMapCellTypeFactory_GetOrCreate(type_ int) IGeographicMapCellType {
GeographicMapCellTypeFactory_EnsureInitialized()

        var registry IGeographicMapCellTypeFactory = GeographicMapCellTypeFactory_GetInstance(); _ = registry
        return registry.ResolveType(type_)
}


func (this *GeographicMapCellTypeFactory) ResolveType(type_ int) IGeographicMapCellType {
        if type_ < 0 {
            panic(errors.New(JavaDesktopString("Negative geographic cell type")))
        }
        var previous []IGeographicMapCellType = this.GeographicMapCellTypeArray; _ = previous
        if type_ >= len(previous) {
            var expanded []IGeographicMapCellType = make([]IGeographicMapCellType, max(type_ + 1, len(previous) * 2)); _ = expanded
            copy(expanded[0:0 + len(previous)], previous[0:0 + len(previous)])
            this.GeographicMapCellTypeArray = expanded
        }
        if this.GeographicMapCellTypeArray[type_] == nil {
            return NewGeographicMapCellType(type_, 0)
        }
        return this.GeographicMapCellTypeArray[type_]
}


func (this *GeographicMapCellTypeFactory) Get(type_ int) IGeographicMapCellType {
        return this.GeographicMapCellTypeArray[type_]
}


func (this *GeographicMapCellTypeFactory) GetGeographicMapCellTypeArray() []IGeographicMapCellType {
        return this.GeographicMapCellTypeArray
}


func (this *GeographicMapCellTypeFactory) GetStartType() int {
        panic(errors.New(fmt.Sprint()))
}


func (this *GeographicMapCellTypeFactory) GetEndType() int {
        panic(errors.New(fmt.Sprint()))
}


func (this *GeographicMapCellTypeFactory) GetEmptyType() int {
        panic(errors.New(fmt.Sprint()))
}


func (this *GeographicMapCellTypeFactory) IsPath(cellType IGeographicMapCellType) bool {
cellType = JavaDesktopDynamic(cellType)

        panic(errors.New(fmt.Sprint()))
}

var GeographicMapCellTypeFactory_classInit JavaClassInit
func GeographicMapCellTypeFactory_EnsureInitialized() {
GeographicMapCellTypeFactory_classInit.Ensure(func() {
GeographicMapCellTypeFactory_Instance = NewGeographicMapCellTypeFactory()
})
}
func GeographicMapCellTypeFactory_Instance_Access() *IGeographicMapCellTypeFactory { GeographicMapCellTypeFactory_EnsureInitialized(); return &GeographicMapCellTypeFactory_Instance }

func (this *GeographicMapCellTypeFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *GeographicMapCellTypeFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
