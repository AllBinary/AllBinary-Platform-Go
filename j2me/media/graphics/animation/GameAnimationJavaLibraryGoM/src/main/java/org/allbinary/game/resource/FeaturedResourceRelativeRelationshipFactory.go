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

type FeaturedResourceRelativeRelationshipFactory struct {
    FeaturedResourceFactory
    BasicArrayListUtil *BasicArrayListUtil
}

var FeaturedResourceRelativeRelationshipFactory_INSTANCE *FeaturedResourceRelativeRelationshipFactory 

func (this *FeaturedResourceRelativeRelationshipFactory) initFields() {
    this.BasicArrayListUtil = BasicArrayListUtil_GetInstance()
}


func NewFeaturedResourceRelativeRelationshipFactory() *FeaturedResourceRelativeRelationshipFactory {
javaObject := new(FeaturedResourceRelativeRelationshipFactory)
 return JavaInit_NewFeaturedResourceRelativeRelationshipFactory(javaObject, javaObject) }
func JavaInit_NewFeaturedResourceRelativeRelationshipFactory(this *FeaturedResourceRelativeRelationshipFactory, javaSelf any) *FeaturedResourceRelativeRelationshipFactory {
FeaturedResourceRelativeRelationshipFactory_EnsureInitialized()

    
    JavaInit_NewFeaturedResourceFactory(&this.FeaturedResourceFactory, javaSelf)
    this.initFields()
    return this
}


func FeaturedResourceRelativeRelationshipFactory_GetInstance() *FeaturedResourceRelativeRelationshipFactory {
FeaturedResourceRelativeRelationshipFactory_EnsureInitialized()

        return (*FeaturedResourceRelativeRelationshipFactory_INSTANCE_Access())
}


// throws Exception
func (this *FeaturedResourceRelativeRelationshipFactory) GetRelativeRelationshipList(resource string, layer IAllBinaryLayer) IBasicArrayList {
layer = JavaDesktopDynamic(layer)

        var featureReleaseList IBasicArrayList = this.GetList(); _ = featureReleaseList
        var size int = this.GetList().Size(); _ = size
        for index := int(0); index < size; index++ {
            var featureInterface ResourceRelativeRelationshipFactoryInterface = func() ResourceRelativeRelationshipFactoryInterface { value := any(featureReleaseList.BasicArrayList_().ObjectArray[index]); if value == nil { var zero ResourceRelativeRelationshipFactoryInterface; return zero }; return value.(ResourceRelativeRelationshipFactoryInterface) }(); _ = featureInterface
            if featureInterface.IsFeature() {
                var list IBasicArrayList = featureInterface.GetResourceRelativeRelationshipList(resource); _ = list
                if list != this.BasicArrayListUtil.GetImmutableInstance() {
                    return this.Duplicate(list, layer)
                }
            }
        }
        panic(errors.New(JavaDesktopString(JavaDesktopString(NewStringMaker().Append("Not available for current feature selection or Resource: ").Append(resource)))))
}


// throws Exception
func (this *FeaturedResourceRelativeRelationshipFactory) Duplicate(list IBasicArrayList, layer IAllBinaryLayer) IBasicArrayList {
list = JavaDesktopDynamic(list)

layer = JavaDesktopDynamic(layer)

        var pointFactory *PointFactory = PointFactory_GetInstance(); _ = pointFactory
        var newList IBasicArrayList = NewBasicArrayListD(); _ = newList
        var size int = list.Size(); _ = size
        for index := int(0); index < size; index++ {
            var relativeRelationship IRelativeRelationship = func() IRelativeRelationship { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero IRelativeRelationship; return zero }; return value.(IRelativeRelationship) }(); _ = relativeRelationship
            newList.Add(NewRelativeLayerRelationship(layer, pointFactory.CreateXY(relativeRelationship.GetX(), relativeRelationship.GetY()), BasicArrayListUtil_GetInstance().GetImmutableInstance()))
        }
        return newList
}


var FeaturedResourceRelativeRelationshipFactory_classInit JavaClassInit
func FeaturedResourceRelativeRelationshipFactory_EnsureInitialized() {
FeaturedResourceRelativeRelationshipFactory_classInit.Ensure(func() {
FeaturedResourceRelativeRelationshipFactory_INSTANCE = NewFeaturedResourceRelativeRelationshipFactory()
})
}
func FeaturedResourceRelativeRelationshipFactory_INSTANCE_Access() **FeaturedResourceRelativeRelationshipFactory { FeaturedResourceRelativeRelationshipFactory_EnsureInitialized(); return &FeaturedResourceRelativeRelationshipFactory_INSTANCE }
