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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type ComboSequenceAI struct {
    SequenceAI
}



func NewComboSequenceAI(artificialIntelligenceInterface []ArtificialIntelligenceInterface, ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) *ComboSequenceAI {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

javaObject := new(ComboSequenceAI)
 return JavaInit_NewComboSequenceAI(javaObject, javaObject, artificialIntelligenceInterface, ownerLayerInterface, gameInput) }
func JavaInit_NewComboSequenceAI(this *ComboSequenceAI, javaSelf any, artificialIntelligenceInterface []ArtificialIntelligenceInterface, ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) *ComboSequenceAI {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

    
        JavaInit_NewSequenceAI(&this.SequenceAI, javaSelf, artificialIntelligenceInterface, ownerLayerInterface, gameInput)
    return this
}


// throws Exception
func (this *ComboSequenceAI) ProcessAI(allBinaryLayerManager IAllBinaryLayerManager) {
allBinaryLayerManager = JavaDesktopDynamic(allBinaryLayerManager)

        var artificialIntelligenceInterfaceArray []ArtificialIntelligenceInterface = this.GetArtificialIntelligenceInterface(); _ = artificialIntelligenceInterfaceArray
        var size int = len(artificialIntelligenceInterfaceArray); _ = size
        for index := int(0); index < size; index++ {
            this.SetIndex(index)
            this.SequenceAI.ProcessAI(allBinaryLayerManager)
        }
}
