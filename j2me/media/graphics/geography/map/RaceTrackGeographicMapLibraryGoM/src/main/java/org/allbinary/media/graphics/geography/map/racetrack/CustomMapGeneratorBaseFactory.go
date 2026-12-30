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

type CustomMapGeneratorBaseFactory struct {
}

// The Java class CustomMapGeneratorBaseFactory has subclasses so its variables are this interface
type ICustomMapGeneratorBaseFactory interface {
    CustomMapGeneratorBaseFactory_() *CustomMapGeneratorBaseFactory
    Create(raceTrackGeographicMap IRaceTrackGeographicMap) ICustomMapGeneratorBase
}

func (this *CustomMapGeneratorBaseFactory) CustomMapGeneratorBaseFactory_() *CustomMapGeneratorBaseFactory {
    return this
}

var CustomMapGeneratorBaseFactory_Instance ICustomMapGeneratorBaseFactory 


func CustomMapGeneratorBaseFactory_GetInstance() ICustomMapGeneratorBaseFactory {
CustomMapGeneratorBaseFactory_EnsureInitialized()

        return (*CustomMapGeneratorBaseFactory_Instance_Access())
}


func NewCustomMapGeneratorBaseFactory() *CustomMapGeneratorBaseFactory {
javaObject := new(CustomMapGeneratorBaseFactory)
 return JavaInit_NewCustomMapGeneratorBaseFactory(javaObject, javaObject) }
func JavaInit_NewCustomMapGeneratorBaseFactory(this *CustomMapGeneratorBaseFactory, javaSelf any) *CustomMapGeneratorBaseFactory {
CustomMapGeneratorBaseFactory_EnsureInitialized()

    
    return this
}


// throws Exception
func (this *CustomMapGeneratorBaseFactory) Create(raceTrackGeographicMap IRaceTrackGeographicMap) ICustomMapGeneratorBase {
raceTrackGeographicMap = JavaDesktopDynamic(raceTrackGeographicMap)

        return NewCustomMapGeneratorBase()
}

var CustomMapGeneratorBaseFactory_classInit JavaClassInit
func CustomMapGeneratorBaseFactory_EnsureInitialized() {
CustomMapGeneratorBaseFactory_classInit.Ensure(func() {
CustomMapGeneratorBaseFactory_Instance = NewCustomMapGeneratorBaseFactory()
})
}
func CustomMapGeneratorBaseFactory_Instance_Access() *ICustomMapGeneratorBaseFactory { CustomMapGeneratorBaseFactory_EnsureInitialized(); return &CustomMapGeneratorBaseFactory_Instance }
