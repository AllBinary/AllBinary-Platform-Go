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

type CollidableCompositeLayer struct {
javaDesktopSelf any

    AllBinaryGameLayer
    CollidableInferface ICollidableBaseBehavior
}

// Implements CollidableInterfaceCompositeInterface

// The Java class CollidableCompositeLayer has subclasses so its variables are this interface
type ICollidableCompositeLayer interface {
    IAllBinaryGameLayer
    CollidableCompositeLayer_() *CollidableCompositeLayer
    GetArtificialIntelligenceInterface() ArtificialIntelligenceInterface
    GetCollidableInferface() ICollidableBaseBehavior
    SetCollidableInferface(collidableInferface ICollidableBaseBehavior)
    ImplmentsCollidableInterface() bool
    ToStringAppend(stringBuffer *StringMaker)
    ToString() string
}

func (this *CollidableCompositeLayer) CollidableCompositeLayer_() *CollidableCompositeLayer {
    return this
}

var CollidableCompositeLayer_NULL_COLLIDABLE_COMPOSITE_LAYER any 

func (this *CollidableCompositeLayer) initFields() {
    this.CollidableInferface = CollidableNeverCollideBehaviorFactory_GetInstance().CreateBehavior()
}


func CollidableCompositeLayer_GetNullInstance() ICollidableCompositeLayer {
CollidableCompositeLayer_EnsureInitialized()

        if (*CollidableCompositeLayer_NULL_COLLIDABLE_COMPOSITE_LAYER_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*CollidableCompositeLayer_NULL_COLLIDABLE_COMPOSITE_LAYER_Access()) = NewCollidableCompositeLayer(StringUtil_GetInstance().EMPTY_STRING, (*RectangleFactory_SINGLETON_Access()), (*ViewPositionBase_NULL_VIEW_POSITION_Access()), CollidableNeverCollideBehaviorFactory_GetInstance())
        }
        return func() ICollidableCompositeLayer { value := any((*CollidableCompositeLayer_NULL_COLLIDABLE_COMPOSITE_LAYER_Access())); if value == nil { var zero ICollidableCompositeLayer; return zero }; return value.(ICollidableCompositeLayer) }()
}


func NewCollidableCompositeLayer(name string, layerInfo *Rectangle, viewPosition IViewPositionBase, collidableBaseBehaviorFactory ICollidableBaseBehaviorFactory) *CollidableCompositeLayer {
viewPosition = JavaDesktopDynamic(viewPosition)

collidableBaseBehaviorFactory = JavaDesktopDynamic(collidableBaseBehaviorFactory)

javaObject := new(CollidableCompositeLayer)
 return JavaInit_NewCollidableCompositeLayer(javaObject, javaObject, name, layerInfo, viewPosition, collidableBaseBehaviorFactory) }
func JavaInit_NewCollidableCompositeLayer(this *CollidableCompositeLayer, javaSelf any, name string, layerInfo *Rectangle, viewPosition IViewPositionBase, collidableBaseBehaviorFactory ICollidableBaseBehaviorFactory) *CollidableCompositeLayer {
this.javaDesktopSelf = javaSelf

viewPosition = JavaDesktopDynamic(viewPosition)

collidableBaseBehaviorFactory = JavaDesktopDynamic(collidableBaseBehaviorFactory)

CollidableCompositeLayer_EnsureInitialized()

    
        JavaInit_NewAllBinaryGameLayer(&this.AllBinaryGameLayer, javaSelf, name, layerInfo, viewPosition)
        this.initFields()
        if collidableBaseBehaviorFactory != CollidableNeverCollideBehaviorFactory_GetInstance() {
            JavaDesktopDynamic[ICollidableCompositeLayer](this).SetCollidableInferface(collidableBaseBehaviorFactory.CreateBehavior())
        }
    return this
}


func (this *CollidableCompositeLayer) GetArtificialIntelligenceInterface() ArtificialIntelligenceInterface {
        ForcedLogUtil_Log(this.CommonStrings.NOT_IMPLEMENTED, this)
        return ArtificialIntelligence_GetInstance()
}


func (this *CollidableCompositeLayer) GetCollidableInferface() ICollidableBaseBehavior {
        return this.CollidableInferface
}


func (this *CollidableCompositeLayer) SetCollidableInferface(collidableInferface ICollidableBaseBehavior) {
collidableInferface = JavaDesktopDynamic(collidableInferface)

        this.CollidableInferface = collidableInferface
}


func (this *CollidableCompositeLayer) ImplmentsCollidableInterface() bool {
        return true
}


func (this *CollidableCompositeLayer) ToStringAppend(stringBuffer *StringMaker) {
        var commonSeps *CommonSeps = CommonSeps_GetInstance(); _ = commonSeps
        this.AllBinaryGameLayer.ToStringAppend(stringBuffer)
        stringBuffer.Append(commonSeps.NEW_LINE)
        stringBuffer.Append(JavaDesktopString(this.GetCollidableInferface()))
}


func (this *CollidableCompositeLayer) ToString() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        JavaDesktopDynamic[ICollidableCompositeLayer](this).ToStringAppend(stringBuffer)
        return JavaDesktopString(stringBuffer)
}

func (this *CollidableCompositeLayer) String() string {
    return JavaDesktopDynamic[ICollidableCompositeLayer](this).ToString()
}

var CollidableCompositeLayer_classInit JavaClassInit
func CollidableCompositeLayer_EnsureInitialized() {
CollidableCompositeLayer_classInit.Ensure(func() {
CollidableCompositeLayer_NULL_COLLIDABLE_COMPOSITE_LAYER = NullUtil_GetInstance().NULL_OBJECT
})
}
func CollidableCompositeLayer_NULL_COLLIDABLE_COMPOSITE_LAYER_Access() *any { CollidableCompositeLayer_EnsureInitialized(); return &CollidableCompositeLayer_NULL_COLLIDABLE_COMPOSITE_LAYER }

func (this *CollidableCompositeLayer) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CollidableCompositeLayer) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
