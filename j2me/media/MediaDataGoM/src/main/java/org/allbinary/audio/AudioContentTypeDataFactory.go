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

type AudioContentTypeDataFactory struct {
    MIME_AUDIO_TONE *AudioContentTypeData
    MIME_AUDIO_AMR *AudioContentTypeData
    MIME_AUDIO_AMR_WB *AudioContentTypeData
    MIME_AUDIO_WAV *AudioContentTypeData
    MIME_AUDIO_MIDI *AudioContentTypeData
    MIME_AUDIO_SP_MIDI *AudioContentTypeData
}

var AudioContentTypeDataFactory_Instance *AudioContentTypeDataFactory 

func (this *AudioContentTypeDataFactory) initFields() {
    this.MIME_AUDIO_TONE = NewAudioContentTypeData("audio/x-tone-seq")
    this.MIME_AUDIO_AMR = NewAudioContentTypeData("audio/amr")
    this.MIME_AUDIO_AMR_WB = NewAudioContentTypeData("audio/amr-wb")
    this.MIME_AUDIO_WAV = NewAudioContentTypeData("audio/x-wav")
    this.MIME_AUDIO_MIDI = NewAudioContentTypeData("audio/midi")
    this.MIME_AUDIO_SP_MIDI = NewAudioContentTypeData("audio/sp-midi")
}


func AudioContentTypeDataFactory_GetInstance() *AudioContentTypeDataFactory {
AudioContentTypeDataFactory_EnsureInitialized()

        return (*AudioContentTypeDataFactory_Instance_Access())
}


func NewAudioContentTypeDataFactory() *AudioContentTypeDataFactory {
javaObject := new(AudioContentTypeDataFactory)
 return JavaInit_NewAudioContentTypeDataFactory(javaObject, javaObject) }
func JavaInit_NewAudioContentTypeDataFactory(this *AudioContentTypeDataFactory, javaSelf any) *AudioContentTypeDataFactory {
AudioContentTypeDataFactory_EnsureInitialized()

    
    this.initFields()
    return this
}

var AudioContentTypeDataFactory_classInit JavaClassInit
func AudioContentTypeDataFactory_EnsureInitialized() {
AudioContentTypeDataFactory_classInit.Ensure(func() {
AudioContentTypeDataFactory_Instance = NewAudioContentTypeDataFactory()
})
}
func AudioContentTypeDataFactory_Instance_Access() **AudioContentTypeDataFactory { AudioContentTypeDataFactory_EnsureInitialized(); return &AudioContentTypeDataFactory_Instance }
