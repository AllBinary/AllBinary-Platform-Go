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

type CollidableBaseBehavior struct {
javaDesktopSelf any

    LogUtil *LogUtil
    CommonStrings *CommonStrings
    LayerCollisionUtil *LayerCollisionUtil
    Collidable bool
}

// Implements CollidableInterface

// The Java class CollidableBaseBehavior has subclasses so its variables are this interface
type ICollidableBaseBehavior interface {
    CollidableBaseBehavior_() *CollidableBaseBehavior
    Update()
    GetName() string
    SetCollidable(collidable bool)
    IsCollidable(ownerLayer ICollidableCompositeLayer) bool
    Collide(ownerLayer ICollidableCompositeLayer, allbinaryCollidableLayer ICollidableCompositeLayer)
    IsCollision(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer) bool
    IsCollisionInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) bool
    CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface)
    Paint(ownerLayer ICollidableCompositeLayer, graphics IGraphics)
    GetCollisionTypeWith(layerInterface IAllBinaryLayer) *CollisionType
}

func (this *CollidableBaseBehavior) CollidableBaseBehavior_() *CollidableBaseBehavior {
    return this
}


func (this *CollidableBaseBehavior) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.LayerCollisionUtil = LayerCollisionUtil_GetInstance()
    this.Collidable = true
}


func NewCollidableBaseBehavior(collidable bool) *CollidableBaseBehavior {
javaObject := new(CollidableBaseBehavior)
 return JavaInit_NewCollidableBaseBehavior(javaObject, javaObject, collidable) }
func JavaInit_NewCollidableBaseBehavior(this *CollidableBaseBehavior, javaSelf any, collidable bool) *CollidableBaseBehavior {
this.javaDesktopSelf = javaSelf

    
    this.initFields()
        this.Collidable = collidable
    return this
}


func (this *CollidableBaseBehavior) Update() {
}


func (this *CollidableBaseBehavior) GetName() string {
        return Java_ClassName(reflect.TypeOf(this))
}


func (this *CollidableBaseBehavior) SetCollidable(collidable bool) {
        this.Collidable = collidable
}


func (this *CollidableBaseBehavior) IsCollidable(ownerLayer ICollidableCompositeLayer) bool {
ownerLayer = JavaDesktopDynamic(ownerLayer)

        return this.Collidable
}


// throws Exception
func (this *CollidableBaseBehavior) Collide(ownerLayer ICollidableCompositeLayer, allbinaryCollidableLayer ICollidableCompositeLayer) {
ownerLayer = JavaDesktopDynamic(ownerLayer)

allbinaryCollidableLayer = JavaDesktopDynamic(allbinaryCollidableLayer)

        panic(errors.New(JavaDesktopString(JavaDesktopString(NewStringMaker().Append(this.CommonStrings.NOT_IMPLEMENTED).Append(CommonLabels_GetInstance().COLON_SEP).Append(Java_ClassName(reflect.TypeOf(this)))))))
}


func (this *CollidableBaseBehavior) IsCollision(ownerLayer ICollidableCompositeLayer, collisionLayer ICollidableCompositeLayer) bool {
ownerLayer = JavaDesktopDynamic(ownerLayer)

collisionLayer = JavaDesktopDynamic(collisionLayer)

        return this.LayerCollisionUtil.IsCollision(ownerLayer, collisionLayer)
}


func (this *CollidableBaseBehavior) IsCollisionInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) bool {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        return this.LayerCollisionUtil.IsCollision(ownerLayer, func() IAllBinaryLayer { value := any(collidableInterfaceCompositeInterface); if value == nil { var zero IAllBinaryLayer; return zero }; return value.(IAllBinaryLayer) }())
}


// throws Exception
func (this *CollidableBaseBehavior) CollideInterface(ownerLayer ICollidableCompositeLayer, collidableInterfaceCompositeInterface CollidableInterfaceCompositeInterface) {
collidableInterfaceCompositeInterface = JavaDesktopDynamic(collidableInterfaceCompositeInterface)

ownerLayer = JavaDesktopDynamic(ownerLayer)

        panic(errors.New(JavaDesktopString(this.CommonStrings.NOT_IMPLEMENTED)))
}


func (this *CollidableBaseBehavior) Paint(ownerLayer ICollidableCompositeLayer, graphics IGraphics) {
ownerLayer = JavaDesktopDynamic(ownerLayer)

graphics = JavaDesktopDynamic(graphics)

}


func (this *CollidableBaseBehavior) GetCollisionTypeWith(layerInterface IAllBinaryLayer) *CollisionType {
layerInterface = JavaDesktopDynamic(layerInterface)

        return CollisionTypeFactory_GetInstance().NONE
}

func (this *CollidableBaseBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CollidableBaseBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
