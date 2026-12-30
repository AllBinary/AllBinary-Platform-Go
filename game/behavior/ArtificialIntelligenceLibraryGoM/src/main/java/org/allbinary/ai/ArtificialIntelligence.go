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

type ArtificialIntelligence struct {
javaDesktopSelf any

}

// Implements ArtificialIntelligenceInterface

// The Java class ArtificialIntelligence has subclasses so its variables are this interface
type IArtificialIntelligence interface {
    ArtificialIntelligence_() *ArtificialIntelligence
    ProcessAI(layerManager IAllBinaryLayerManager)
    GetId() int
}

func (this *ArtificialIntelligence) ArtificialIntelligence_() *ArtificialIntelligence {
    return this
}

var ArtificialIntelligence_AI_ID int = 2
var ArtificialIntelligence_Instance IArtificialIntelligence 


func ArtificialIntelligence_GetInstance() IArtificialIntelligence {
ArtificialIntelligence_EnsureInitialized()

        return (*ArtificialIntelligence_Instance_Access())
}


func NewArtificialIntelligence() *ArtificialIntelligence {
javaObject := new(ArtificialIntelligence)
 return JavaInit_NewArtificialIntelligence(javaObject, javaObject) }
func JavaInit_NewArtificialIntelligence(this *ArtificialIntelligence, javaSelf any) *ArtificialIntelligence {
this.javaDesktopSelf = javaSelf

ArtificialIntelligence_EnsureInitialized()

    
    return this
}


// throws Exception
func (this *ArtificialIntelligence) ProcessAI(layerManager IAllBinaryLayerManager) {
layerManager = JavaDesktopDynamic(layerManager)

}


func (this *ArtificialIntelligence) GetId() int {
        return 1
}

var ArtificialIntelligence_classInit JavaClassInit
func ArtificialIntelligence_EnsureInitialized() {
ArtificialIntelligence_classInit.Ensure(func() {
ArtificialIntelligence_Instance = NewArtificialIntelligence()
})
}
func ArtificialIntelligence_Instance_Access() *IArtificialIntelligence { ArtificialIntelligence_EnsureInitialized(); return &ArtificialIntelligence_Instance }

func (this *ArtificialIntelligence) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ArtificialIntelligence) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
