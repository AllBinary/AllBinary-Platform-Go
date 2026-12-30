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

type SpriteFactory struct {
    LogUtil *LogUtil
}

// Implements SpriteFactoryInterface

var SpriteFactory_Instance *SpriteFactory 

func (this *SpriteFactory) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}

func NewSpriteFactory() *SpriteFactory {
javaObject := new(SpriteFactory)
 return JavaInit_NewSpriteFactory(javaObject, javaObject) }
func JavaInit_NewSpriteFactory(this *SpriteFactory, javaSelf any) *SpriteFactory {
SpriteFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func SpriteFactory_GetInstance() *SpriteFactory {
SpriteFactory_EnsureInitialized()

        return (*SpriteFactory_Instance_Access())
}


func (this *SpriteFactory) CreateSprite(image IImage, frameWidth int, frameHeight int) ISprite {
image = JavaDesktopDynamic(image)

        return NewSprite(image, frameWidth, frameHeight)
}


var SpriteFactory_classInit JavaClassInit
func SpriteFactory_EnsureInitialized() {
SpriteFactory_classInit.Ensure(func() {
SpriteFactory_Instance = NewSpriteFactory()
})
}
func SpriteFactory_Instance_Access() **SpriteFactory { SpriteFactory_EnsureInitialized(); return &SpriteFactory_Instance }
