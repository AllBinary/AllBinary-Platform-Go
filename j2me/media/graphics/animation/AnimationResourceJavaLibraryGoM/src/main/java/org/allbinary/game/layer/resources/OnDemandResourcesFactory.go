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

type OnDemandResourcesFactory struct {
javaDesktopSelf any

}

// The Java class OnDemandResourcesFactory has subclasses so its variables are this interface
type IOnDemandResourcesFactory interface {
    OnDemandResourcesFactory_() *OnDemandResourcesFactory
    Size() int
    Remove(layerId int) IOnDemandResources
}

func (this *OnDemandResourcesFactory) OnDemandResourcesFactory_() *OnDemandResourcesFactory {
    return this
}


func NewOnDemandResourcesFactory() *OnDemandResourcesFactory {
javaObject := new(OnDemandResourcesFactory)
 return JavaInit_NewOnDemandResourcesFactory(javaObject, javaObject) }
func JavaInit_NewOnDemandResourcesFactory(this *OnDemandResourcesFactory, javaSelf any) *OnDemandResourcesFactory {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *OnDemandResourcesFactory) Size() int {
        return 0
}


func (this *OnDemandResourcesFactory) Remove(layerId int) IOnDemandResources {
        return (*OnDemandResources_NULL_ON_DEMAND_RESOURCES_Access())
}

func (this *OnDemandResourcesFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *OnDemandResourcesFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
