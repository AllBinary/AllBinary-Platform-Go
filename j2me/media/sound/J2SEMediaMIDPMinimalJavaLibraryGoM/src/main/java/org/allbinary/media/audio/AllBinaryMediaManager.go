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

//J2SEMediaMIDPMinimalJavaLibrary
type AllBinaryMediaManager struct {
}

var AllBinaryMediaManager_CLASS_LOCK_OBJECT *SynchObject 
var AllBinaryMediaManager_THIS string = "AllBinaryMediaManagerPC"
var AllBinaryMediaManager_CREATE_PLAYER string = "createPlayer"


func NewAllBinaryMediaManager() *AllBinaryMediaManager {
javaObject := new(AllBinaryMediaManager)
 return JavaInit_NewAllBinaryMediaManager(javaObject, javaObject) }
func JavaInit_NewAllBinaryMediaManager(this *AllBinaryMediaManager, javaSelf any) *AllBinaryMediaManager {
AllBinaryMediaManager_EnsureInitialized()

    
    return this
}


func AllBinaryMediaManager_IsMuted() bool {
AllBinaryMediaManager_EnsureInitialized()

        return false
}


func AllBinaryMediaManager_SetMuted(aMuted bool) {
AllBinaryMediaManager_EnsureInitialized()

}


func AllBinaryMediaManager_Update() bool {
AllBinaryMediaManager_EnsureInitialized()

        return true
}


// throws Exception
func AllBinaryMediaManager_Init(soundsFactoryInterface SoundsFactoryInterface) {
soundsFactoryInterface = JavaDesktopDynamic(soundsFactoryInterface)

AllBinaryMediaManager_EnsureInitialized()

        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        var commonString *CommonStrings = CommonStrings_GetInstance(); _ = commonString
        logUtil.PutF(commonString.START, AllBinaryMediaManager_THIS, commonString.INIT)
        ProgressCanvasFactory_GetInstance().AddNormalPortion(50, "Media Manager")
        NewSounds(soundsFactoryInterface).Init()
}


// throws Exception
func AllBinaryMediaManager_Shutdown(soundsFactoryInterface SoundsFactoryInterface) {
soundsFactoryInterface = JavaDesktopDynamic(soundsFactoryInterface)

AllBinaryMediaManager_EnsureInitialized()

        NewSounds(soundsFactoryInterface).StopAll()
        NewSounds(soundsFactoryInterface).CloseAll()
        TsUtil_GetInstance().Gc()
}


// throws Exception
func AllBinaryMediaManager_CreatePlayer(resource string) Player {
AllBinaryMediaManager_EnsureInitialized()

        if resource != "" && Manager_TONE_DEVICE_LOCATOR != "" && strings.HasPrefix(resource, Manager_TONE_DEVICE_LOCATOR) {
            return AllBinaryMediaManager_CreatePlayerFromInputStream(NewByteArrayInputStream(NullUtil_GetInstance().NULL_BYTE_ARRAY), AudioContentTypeDataFactory_GetInstance().MIME_AUDIO_TONE.GetName())
        } else if Features_GetInstance().IsFeature(GameFeatureFactory_GetInstance().SOUND) {
            if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 Player) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
                var commonString *CommonStrings = CommonStrings_GetInstance(); _ = commonString
                logUtil.Put(commonString.EXCEPTION, AllBinaryMediaManager_THIS, AllBinaryMediaManager_CREATE_PLAYER, e)
                tryControl1, tryResult1 = 1, (*NoPlayer_NO_PLAYER_Access()); return
                    }
                }()
                var inputStream IInputStream = ResourceUtil_GetInstance().GetResourceAsStream(resource); _ = inputStream
                var bufferedInputStream *BufferedInputStream = NewBufferedInputStream(inputStream); _ = bufferedInputStream
                tryControl1, tryResult1 = 1, NewPCClipWavPlayer(bufferedInputStream); return
                return
            }(); tryControl1 == 1 {
                return tryResult1
            }
        } else {
            return (*NoPlayer_NO_PLAYER_Access())
        }
    panic("unreachable")
}


// throws IOException, MediaException
func AllBinaryMediaManager_CreatePlayerFromInputStream(stream IInputStream, type_ string) Player {
AllBinaryMediaManager_EnsureInitialized()

        panic(errors.New(JavaDesktopString("No Impl")))
}


// throws MediaException
func AllBinaryMediaManager_PlayTone(frequency int, time int, volume int) {
AllBinaryMediaManager_EnsureInitialized()

        { // synchronized (AllBinaryMediaManager_CLASS_LOCK_OBJECT)
            panic(errors.New(JavaDesktopString("No Impl")))
        }
}


func AllBinaryMediaManager_IsInitialized() bool {
AllBinaryMediaManager_EnsureInitialized()

        return true
}

var AllBinaryMediaManager_classInit JavaClassInit
func AllBinaryMediaManager_EnsureInitialized() {
AllBinaryMediaManager_classInit.Ensure(func() {
AllBinaryMediaManager_CLASS_LOCK_OBJECT = NewSynchObject()
})
}
func AllBinaryMediaManager_CLASS_LOCK_OBJECT_Access() **SynchObject { AllBinaryMediaManager_EnsureInitialized(); return &AllBinaryMediaManager_CLASS_LOCK_OBJECT }
