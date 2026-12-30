/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type GeographicMapCellHistoryProgressBase struct {
javaDesktopSelf any

}

// The Java class GeographicMapCellHistoryProgressBase has subclasses so its variables are this interface
type IGeographicMapCellHistoryProgressBase interface {
    GeographicMapCellHistoryProgressBase_() *GeographicMapCellHistoryProgressBase
    Init()
    IsAnyProgress() bool
}

func (this *GeographicMapCellHistoryProgressBase) GeographicMapCellHistoryProgressBase_() *GeographicMapCellHistoryProgressBase {
    return this
}

var GeographicMapCellHistoryProgressBase_Instance IGeographicMapCellHistoryProgressBase 


func GeographicMapCellHistoryProgressBase_GetInstance() IGeographicMapCellHistoryProgressBase {
GeographicMapCellHistoryProgressBase_EnsureInitialized()

        return (*GeographicMapCellHistoryProgressBase_Instance_Access())
}


func NewGeographicMapCellHistoryProgressBase() *GeographicMapCellHistoryProgressBase {
javaObject := new(GeographicMapCellHistoryProgressBase)
 return JavaInit_NewGeographicMapCellHistoryProgressBase(javaObject, javaObject) }
func JavaInit_NewGeographicMapCellHistoryProgressBase(this *GeographicMapCellHistoryProgressBase, javaSelf any) *GeographicMapCellHistoryProgressBase {
this.javaDesktopSelf = javaSelf

GeographicMapCellHistoryProgressBase_EnsureInitialized()

    
    return this
}


func (this *GeographicMapCellHistoryProgressBase) Init() {
        panic(errors.New(fmt.Sprint()))
}


func (this *GeographicMapCellHistoryProgressBase) IsAnyProgress() bool {
        panic(errors.New(fmt.Sprint()))
}

var GeographicMapCellHistoryProgressBase_classInit JavaClassInit
func GeographicMapCellHistoryProgressBase_EnsureInitialized() {
GeographicMapCellHistoryProgressBase_classInit.Ensure(func() {
GeographicMapCellHistoryProgressBase_Instance = NewGeographicMapCellHistoryProgressBase()
})
}
func GeographicMapCellHistoryProgressBase_Instance_Access() *IGeographicMapCellHistoryProgressBase { GeographicMapCellHistoryProgressBase_EnsureInitialized(); return &GeographicMapCellHistoryProgressBase_Instance }

func (this *GeographicMapCellHistoryProgressBase) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *GeographicMapCellHistoryProgressBase) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
