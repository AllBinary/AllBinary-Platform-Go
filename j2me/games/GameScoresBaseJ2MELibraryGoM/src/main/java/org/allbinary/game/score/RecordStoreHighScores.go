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

type RecordStoreHighScores struct {
    HighScores
    LockObject *SynchObject
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    PlatformRecordIdUtil *PlatformRecordIdUtil
    TsUtil *TsUtil
    RECORD_ID string
    MAXHIGHSCORES int
    GameInfo *GameInfo
    AbeClientInformation AbeClientInformationInterface
    RecordComparatorInterface RecordComparator
}

var RecordStoreHighScores_CLASS_LOCK_OBJECT *SynchObject 
var RecordStoreHighScores_HashTable *ABHashtable[any, any] 

func (this *RecordStoreHighScores) initFields() {
    this.LockObject = NewSynchObject()
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.PlatformRecordIdUtil = PlatformRecordIdUtil_GetInstance()
    this.TsUtil = TsUtil_GetInstance()
    this.RECORD_ID = "_HS"
    this.MAXHIGHSCORES = 100
    
    
    
}


func NewRecordStoreHighScores(abeClientInformation AbeClientInformationInterface, gameInfo *GameInfo, name string, heading string, columnTwoHeading string, recordComparatorInterface RecordComparator) *RecordStoreHighScores {
abeClientInformation = JavaDesktopDynamic(abeClientInformation)

recordComparatorInterface = JavaDesktopDynamic(recordComparatorInterface)

javaObject := new(RecordStoreHighScores)
 return JavaInit_NewRecordStoreHighScores(javaObject, javaObject, abeClientInformation, gameInfo, name, heading, columnTwoHeading, recordComparatorInterface) }
func JavaInit_NewRecordStoreHighScores(this *RecordStoreHighScores, javaSelf any, abeClientInformation AbeClientInformationInterface, gameInfo *GameInfo, name string, heading string, columnTwoHeading string, recordComparatorInterface RecordComparator) *RecordStoreHighScores {
abeClientInformation = JavaDesktopDynamic(abeClientInformation)

recordComparatorInterface = JavaDesktopDynamic(recordComparatorInterface)

RecordStoreHighScores_EnsureInitialized()

    
        JavaInit_NewHighScores(&this.HighScores, javaSelf, name, heading, columnTwoHeading)
        this.initFields()
        this.AbeClientInformation = abeClientInformation
        this.GameInfo = gameInfo
        this.RecordComparatorInterface = recordComparatorInterface
        this.Load()
    return this
}


func RecordStoreHighScores_GetInstance(abeClientInformation AbeClientInformationInterface, gameInfo *GameInfo, highScoreName string, heading string, columnTwoHeading string, recordComparatorInterface RecordComparator) IHighScores {
abeClientInformation = JavaDesktopDynamic(abeClientInformation)

recordComparatorInterface = JavaDesktopDynamic(recordComparatorInterface)

RecordStoreHighScores_EnsureInitialized()

        { // synchronized (RecordStoreHighScores_CLASS_LOCK_OBJECT)
            var highScoresCanBeNull any = (*RecordStoreHighScores_HashTable_Access()).Get(func() any { value := any(highScoreName); if value == nil { var zero any; return zero }; return value.(any) }()); _ = highScoresCanBeNull
            if highScoresCanBeNull == nil {
                var highScores IHighScores = NewRecordStoreHighScores(abeClientInformation, gameInfo, highScoreName, heading, columnTwoHeading, recordComparatorInterface); _ = highScores
                (*RecordStoreHighScores_HashTable_Access()).Put(highScores.GetName(), highScores)
                return highScores
            }
            return func() IHighScores { value := any(highScoresCanBeNull); if value == nil { var zero IHighScores; return zero }; return value.(IHighScores) }()
        }
    panic("unreachable")
}


func (this *RecordStoreHighScores) GetRecordId(abeClientInformation AbeClientInformationInterface) string {
abeClientInformation = JavaDesktopDynamic(abeClientInformation)

        return this.PlatformRecordIdUtil.GetRecordId(abeClientInformation, JavaDesktopString(NewStringMaker().Append(CommonSeps_GetInstance().UNDERSCORE).Append(this.GetName()).Append(this.RECORD_ID)))
}


func (this *RecordStoreHighScores) AddHighScore(newHighScore *HighScore) {
        { // synchronized (this.LockObject)
            var recordStore IRecordStore = (*NullRecordStore_NULL_RECORD_STORE_Access()); _ = recordStore
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.ADD, e)
                    }
                if tryControl2 := func() (tryControl2 int) {
                    defer func() {
                        if recovered := recover(); recovered != nil {
                            e := Java_ToError(recovered)
                            _ = e
                    this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.ADD, e)
                        }
                    }()
                    if recordStore != nil {
                        PreLogUtil_Put("Closing RecordStore", this, this.CommonStrings.ADD)
                        recordStore.CloseRecordStore()
                    }
                    return
                }(); tryControl2 == 1 {
                    tryControl1 = 1; return
                }
                }()
                this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append("Adding HighScore: ").Appendlong(newHighScore.GetScore())), this, this.CommonStrings.ADD)
                if this.IsTooManyHighScores() {
                    this.LogUtil.PutF("Removing Lowest Score", this, this.CommonStrings.ADD)
                    this.RemoveLowestHighScore()
                }
                recordStore = RecordStore_OpenRecordStore(this.GetRecordId(this.AbeClientInformation), true)
                var highScoreBytes []int8 = newHighScore.GetAsBytes(); _ = highScoreBytes
                var recordId int = recordStore.AddRecord(highScoreBytes, 0, len(highScoreBytes)); _ = recordId
                this.Load()
                return
            }(); tryControl1 == 1 {
                return
            }
        }
}


func (this *RecordStoreHighScores) RemoveLowestHighScore() {
        var recordStore IRecordStore = (*NullRecordStore_NULL_RECORD_STORE_Access()); _ = recordStore
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "removeLowestHighScore", e)
                }
            if tryControl2 := func() (tryControl2 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "removeLowestHighScore", e)
                    }
                }()
                if recordStore != nil {
                    PreLogUtil_Put("Closing RecordStore", this, "removeLowestHighScore")
                    recordStore.CloseRecordStore()
                }
                return
            }(); tryControl2 == 1 {
                tryControl1 = 1; return
            }
            }()
            recordStore = RecordStore_OpenRecordStore(this.GetRecordId(this.AbeClientInformation), true)
            var recordEnum RecordEnumeration = recordStore.EnumerateRecords((*NullRecordFilter_NULL_RECORD_FILTER_Access()), (*NullRecordComparator_NULL_RECORD_COMPARATOR_Access()), true); _ = recordEnum
            var scoreComparator *ScoreComparator = (func() *ScoreComparator { value := any(this.RecordComparatorInterface); if value == nil { var zero *ScoreComparator; return zero }; return value.(*ScoreComparator) }()); _ = scoreComparator
            var bestHighScore *HighScore = NewHighScore(-1, "none", (*GameInfo_NONE_Access()), scoreComparator.GetBestScore()); _ = bestHighScore
            var recordAsBytes []int8; _ = recordAsBytes
            var byteArrayInputStream *ByteArrayInputStream; _ = byteArrayInputStream
            var inputStream IDataInputStream; _ = inputStream
            for recordEnum.HasNextElement() {
                var id int = recordEnum.NextRecordId(); _ = id
                recordAsBytes = this.TsUtil.GetRecord(recordStore, id)
                if recordAsBytes != nil {
                    byteArrayInputStream = NewByteArrayInputStream(recordAsBytes)
                    inputStream = NewDataInputStream(byteArrayInputStream)
                    var name string = inputStream.ReadUTF(); _ = name
                    var nextScore int64 = inputStream.ReadLong(); _ = nextScore
                    var nextCurrentHighScore *HighScore = NewHighScore(id, name, (*GameInfo_NONE_Access()), nextScore); _ = nextCurrentHighScore
                    if this.RecordComparatorInterface.Compare(nextCurrentHighScore.GetAsBytes(), bestHighScore.GetAsBytes()) == RecordComparator_FOLLOWS {
                        bestHighScore = nextCurrentHighScore
                    }
                }
            }
            if bestHighScore.GetId() != -1 {
                this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append("Removing Lowest HighScore: ").Appendlong(bestHighScore.GetScore())), this, this.CommonStrings.LOAD)
                recordStore.DeleteRecord(bestHighScore.GetId())
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *RecordStoreHighScores) Load() {
        var recordStore IRecordStore = (*NullRecordStore_NULL_RECORD_STORE_Access()); _ = recordStore
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put("No High Scores", this, this.CommonStrings.LOAD, e)
                }
            if tryControl2 := func() (tryControl2 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.LOAD, e)
                    }
                }()
                if recordStore != nil {
                    PreLogUtil_Put("Closing RecordStore", this, this.CommonStrings.LOAD)
                    recordStore.CloseRecordStore()
                }
                return
            }(); tryControl2 == 1 {
                tryControl1 = 1; return
            }
            }()
            recordStore = RecordStore_OpenRecordStore(this.GetRecordId(this.AbeClientInformation), true)
            this.SetList(NewBasicArrayListD())
            var recordEnum RecordEnumeration = recordStore.EnumerateRecords((*NullRecordFilter_NULL_RECORD_FILTER_Access()), (*NullRecordComparator_NULL_RECORD_COMPARATOR_Access()), true); _ = recordEnum
            var recordAsBytes []int8; _ = recordAsBytes
            var byteArrayInputStream *ByteArrayInputStream; _ = byteArrayInputStream
            var inputStream IDataInputStream; _ = inputStream
            for recordEnum.HasNextElement() {
                var id int = recordEnum.NextRecordId(); _ = id
                recordAsBytes = this.TsUtil.GetRecord(recordStore, id)
                if recordAsBytes != nil {
                    byteArrayInputStream = NewByteArrayInputStream(recordAsBytes)
                    inputStream = NewDataInputStream(byteArrayInputStream)
                    if tryControl2 := func() (tryControl2 int) {
                        defer func() {
                            if recovered := recover(); recovered != nil {
                                e := Java_ToError(recovered)
                                _ = e
                        this.LogUtil.Put("EOF", this, this.CommonStrings.LOAD, e)
                        panic(e)
                            }
                        }()
                        var name string = inputStream.ReadUTF(); _ = name
                        var score int64 = inputStream.ReadLong(); _ = score
                        var newHighScore *HighScore = NewHighScore(id, name, (*GameInfo_NONE_Access()), score); _ = newHighScore
                        var list IBasicArrayList = this.GetList(); _ = list
                        var size int = list.Size(); _ = size
                        var lastIndex int = size; _ = lastIndex
                        for index := int(0); index < size; index++ {
                            var highScore *HighScore = func() *HighScore { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero *HighScore; return zero }; return value.(*HighScore) }(); _ = highScore
                            if this.RecordComparatorInterface.Compare(newHighScore.GetAsBytes(), highScore.GetAsBytes()) == RecordComparator_PRECEDES {
                                lastIndex = index
                                break
                            }
                        }
                        list.AddAt(lastIndex, newHighScore)
                        return
                    }(); tryControl2 == 1 {
                        tryControl1 = 1; return
                    }
                }
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *RecordStoreHighScores) IsTooManyHighScores() bool {
        if this.GetList() != nil && this.GetList().Size() < this.MAXHIGHSCORES {
            return false
        } else {
            this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append("HighScores RecordStore Max Reached: ").Appendint(this.MAXHIGHSCORES)), this, "isTooManyHighScores")
            return true
        }
    panic("unreachable")
}


// throws Exception
func (this *RecordStoreHighScores) IsBestScore(newHighScore *HighScore) bool {
        { // synchronized (this.LockObject)
            if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 bool) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.ADD, e)
                panic(e)
                    }
                }()
                if !this.IsTooManyHighScores() {
                    this.LogUtil.PutF("Slot Available for a High Score", this, "isBestScore")
                    tryControl1, tryResult1 = 1, true; return
                } else {
                    var list IBasicArrayList = this.GetList(); _ = list
                    var size int = list.Size(); _ = size
                    for index := int(0); index < size; index++ {
                        var highScore *HighScore = func() *HighScore { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero *HighScore; return zero }; return value.(*HighScore) }(); _ = highScore
                        if this.RecordComparatorInterface.Compare(newHighScore.GetAsBytes(), highScore.GetAsBytes()) == RecordComparator_FOLLOWS {
                            this.LogUtil.PutF("Obtained a High Score", this, "isBestScore")
                            tryControl1, tryResult1 = 1, true; return
                        }
                    }
                }
                this.LogUtil.PutF("Not a High Score", this, "isBestScore")
                tryControl1, tryResult1 = 1, false; return
                return
            }(); tryControl1 == 1 {
                return tryResult1
            }
        }
    panic("unreachable")
}


func (this *RecordStoreHighScores) ToString() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(this.HighScores.ToString())
        var list IBasicArrayList = this.GetList(); _ = list
        var size int = list.Size(); _ = size
        for index := int(0); index < size; index++ {
            var highScore *HighScore = func() *HighScore { value := any(list.BasicArrayList_().ObjectArray[index]); if value == nil { var zero *HighScore; return zero }; return value.(*HighScore) }(); _ = highScore
            stringBuffer.Append(highScore.GetScoreString())
            stringBuffer.Append(CommonSeps_GetInstance().COMMA_SEP)
        }
        return JavaDesktopString(stringBuffer)
}

func (this *RecordStoreHighScores) String() string {
    return this.ToString()
}

var RecordStoreHighScores_classInit JavaClassInit
func RecordStoreHighScores_EnsureInitialized() {
RecordStoreHighScores_classInit.Ensure(func() {
RecordStoreHighScores_CLASS_LOCK_OBJECT = NewSynchObject()
RecordStoreHighScores_HashTable = StdUtil_GetInstance().CreateHashtable()
})
}
func RecordStoreHighScores_CLASS_LOCK_OBJECT_Access() **SynchObject { RecordStoreHighScores_EnsureInitialized(); return &RecordStoreHighScores_CLASS_LOCK_OBJECT }
func RecordStoreHighScores_HashTable_Access() **ABHashtable[any, any] { RecordStoreHighScores_EnsureInitialized(); return &RecordStoreHighScores_HashTable }
