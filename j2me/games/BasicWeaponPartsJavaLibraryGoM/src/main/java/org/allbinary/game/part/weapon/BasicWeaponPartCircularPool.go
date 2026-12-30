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

type BasicWeaponPartCircularPool struct {
    LockObject *SynchObject
    BasicWeaponPart IBasicWeaponPart
}

var BasicWeaponPartCircularPool_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL *BasicWeaponPartCircularPool 

func (this *BasicWeaponPartCircularPool) initFields() {
    this.LockObject = NewSynchObject()
    this.BasicWeaponPart = (*BasicWeaponPart_NULL_BASIC_WEAPON_PART_Access())
}

func NewBasicWeaponPartCircularPool() *BasicWeaponPartCircularPool {
javaObject := new(BasicWeaponPartCircularPool)
 return JavaInit_NewBasicWeaponPartCircularPool(javaObject, javaObject) }
func JavaInit_NewBasicWeaponPartCircularPool(this *BasicWeaponPartCircularPool, javaSelf any) *BasicWeaponPartCircularPool {
BasicWeaponPartCircularPool_EnsureInitialized()

    
    this.initFields()
    return this
}


// throws Exception
func (this *BasicWeaponPartCircularPool) Init(basicWeaponPartFactoryInterface BasicWeaponPartFactoryInterface) {
basicWeaponPartFactoryInterface = JavaDesktopDynamic(basicWeaponPartFactoryInterface)

        this.BasicWeaponPart = basicWeaponPartFactoryInterface.GetInstance()
}


// throws Exception
func (this *BasicWeaponPartCircularPool) GetInstance(sourceLayerInterface IAllBinaryLayer, weaponProperties *WeaponProperties, scoreableInterface ScoreableInterface, relativeRelationship IRelativeRelationship) IBasicWeaponPart {
scoreableInterface = JavaDesktopDynamic(scoreableInterface)

sourceLayerInterface = JavaDesktopDynamic(sourceLayerInterface)

relativeRelationship = JavaDesktopDynamic(relativeRelationship)

        { // synchronized (this.LockObject)
            this.BasicWeaponPart.Init(sourceLayerInterface, weaponProperties, scoreableInterface, relativeRelationship)
            return this.BasicWeaponPart
        }
    panic("unreachable")
}

var BasicWeaponPartCircularPool_classInit JavaClassInit
func BasicWeaponPartCircularPool_EnsureInitialized() {
BasicWeaponPartCircularPool_classInit.Ensure(func() {
BasicWeaponPartCircularPool_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL = NewBasicWeaponPartCircularPool()
})
}
func BasicWeaponPartCircularPool_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL_Access() **BasicWeaponPartCircularPool { BasicWeaponPartCircularPool_EnsureInitialized(); return &BasicWeaponPartCircularPool_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL }
