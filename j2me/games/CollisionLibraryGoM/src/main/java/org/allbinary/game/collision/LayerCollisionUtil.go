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

type LayerCollisionUtil struct {
    CollisionProcessor ICollisionProcessor
}

var LayerCollisionUtil_Instance *LayerCollisionUtil 

func (this *LayerCollisionUtil) initFields() {
    
}


func LayerCollisionUtil_GetInstance() *LayerCollisionUtil {
LayerCollisionUtil_EnsureInitialized()

        return (*LayerCollisionUtil_Instance_Access())
}


func NewLayerCollisionUtil() *LayerCollisionUtil {
javaObject := new(LayerCollisionUtil)
 return JavaInit_NewLayerCollisionUtil(javaObject, javaObject) }
func JavaInit_NewLayerCollisionUtil(this *LayerCollisionUtil, javaSelf any) *LayerCollisionUtil {
LayerCollisionUtil_EnsureInitialized()

    
    this.initFields()
        var features *Features = Features_GetInstance(); _ = features
        var gameFeatureFactory *GameFeatureFactory = GameFeatureFactory_GetInstance(); _ = gameFeatureFactory
        if OpenGLFeatureUtil_GetInstance().IsAnyThreed() && !features.IsFeature(gameFeatureFactory.COLLISIONS_FORCED_TWO_DIMENSIONAL) {
            this.CollisionProcessor = NewCollisionThreedProcessor()
        } else {
            this.CollisionProcessor = NewCollision2DProcessor()
        }
    return this
}


func (this *LayerCollisionUtil) IsCollision(myLayer IAllBinaryLayer, myLayer2 IAllBinaryLayer) bool {
myLayer = JavaDesktopDynamic(myLayer)

myLayer2 = JavaDesktopDynamic(myLayer2)

        return this.CollisionProcessor.IsCollision(myLayer, myLayer2)
}

var LayerCollisionUtil_classInit JavaClassInit
func LayerCollisionUtil_EnsureInitialized() {
LayerCollisionUtil_classInit.Ensure(func() {
LayerCollisionUtil_Instance = NewLayerCollisionUtil()
})
}
func LayerCollisionUtil_Instance_Access() **LayerCollisionUtil { LayerCollisionUtil_EnsureInitialized(); return &LayerCollisionUtil_Instance }
