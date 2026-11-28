package workflow

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/device"
	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/mifare"
	"github.com/BennyThink/NFCX/internal/nfc"
)

const KeyRecoveryTotalSteps = 5

const (
	defaultRecoveryDarksideTimeout   = time.Hour
	defaultRecoveryNestedTimeout     = 30 * time.Minute
	defaultRecoveryHardnestedTimeout = 6 * time.Hour
)

type KeyRecoveryStage string

const (
	KeyRecoveryCommonKeys KeyRecoveryStage = "common_keys"
	KeyRecoveryDarkside   KeyRecoveryStage = "darkside"
	KeyRecoveryNested     KeyRecoveryStage = "nested"
	KeyRecoveryHardnested KeyRecoveryStage = "hardnested"
	KeyRecoveryReadiness  KeyRecoveryStage = "readiness"
)

type KeyRecoveryStepStatus string

const (
	KeyRecoveryPending     KeyRecoveryStepStatus = "pending"
	KeyRecoveryRunning     KeyRecoveryStepStatus = "running"
	KeyRecoveryCompleted   KeyRecoveryStepStatus = "completed"
	KeyRecoverySkipped     KeyRecoveryStepStatus = "skipped"
	KeyRecoveryFailed      KeyRecoveryStepStatus = "failed"
	KeyRecoveryUnavailable KeyRecoveryStepStatus = "unavailable"
)

type KeyRecoveryOutcome string

const (
	KeyRecoveryComplete KeyRecoveryOutcome = "complete"
	KeyRecoveryPartial  KeyRecoveryOutcome = "partial"
	KeyRecoveryFailure  KeyRecoveryOutcome = "failed"
)

type KeyRecoveryStep struct {
	Number  int
	Stage   KeyRecoveryStage
	Label   string
	Status  KeyRecoveryStepStatus
	Message string
}

type KeyRecoveryEvent struct {
	Step          int
	Stage         KeyRecoveryStage
	Status        KeyRecoveryStepStatus
	Progress      int
	Indeterminate bool
	Message       string
	Sector        int
	KeyType       nfc.KeyType
	KeyTypeSet    bool
	Attempted     int
	Found         int
	Attack        *attack.AttackEvent
}

type KeyRecoveryRequest struct {
	TaskID            string
	Card              nfc.CardInfo
	Device            nfc.DeviceInfo
	Authorized        bool
	DarksideTimeout   time.Duration
	NestedTimeout     time.Duration
	HardnestedTimeout time.Duration

	// CloudKeys is an optional external dictionary used by the step-1 scan.
	CloudKeys *keys.CloudKeys
	// CloudLimit bounds how many cloud keys step 1 may try.
	CloudLimit int
	// ScanBudget bounds the whole step-1 dictionary scan.
	ScanBudget time.Duration
	// CloudSlots bounds how many slots the cloud tier walks.
	CloudSlots      int
	TemporaryPolicy attack.TemporaryPolicy
}

type KeyRecoveryResult struct {
	// CloudAPIKeys is how many candidates the per-UID service returned.
	CloudAPIKeys int

	Card                nfc.CardInfo
	Steps               []KeyRecoveryStep
	Outcome             KeyRecoveryOutcome
	Scan                KeyScanResult
	MFCUK               MFCUKPipelineResult
	MFoC                MFoCResult
	Hardnested          HardnestedResult
	Read                DumpResult
	VerifiedKeySlots    int
	CoveredSectors      int
	ReadableSectors     int
	TotalSectors        int
	DumpComplete        bool
	FailedStep          int
	FailedStage         KeyRecoveryStage
	Reason              string
	HardnestedAvailable bool
}

type KeyRecoveryError struct {
	Step  int
	Stage KeyRecoveryStage
	Cause error
}

func (e *KeyRecoveryError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("密钥恢复第 %d/%d 步（%s）失败：%v", e.Step, KeyRecoveryTotalSteps, recoveryStageLabel(e.Stage), e.Cause)
}

func (e *KeyRecoveryError) Unwrap() error { return e.Cause }

type keyRecoveryScanner interface {
	Scan(context.Context, KeyScanRequest, func(KeyScanProgress)) (KeyScanResult, error)
}

type keyRecoveryMFCUK interface {
	Run(context.Context, MFCUKPipelineRequest, func(attack.AttackEvent)) (MFCUKPipelineResult, error)
}

type keyRecoveryMFoC interface {
	Run(context.Context, MFoCRequest, func(attack.AttackEvent)) (MFoCResult, error)
}

type keyRecoveryHardnested interface {
	Available(context.Context) error
	Run(context.Context, HardnestedRequest, func(attack.AttackEvent)) (HardnestedResult, error)
}

type keyRecoveryReader interface {
	ReadCard(context.Context, DumpRequest) (DumpResult, error)
}

type KeyRecoveryService struct {
	scanner    keyRecoveryScanner
	keys       *keys.Store
	mfcuk      keyRecoveryMFCUK
	mfoc       keyRecoveryMFoC
	hardnested keyRecoveryHardnested
	reader     keyRecoveryReader
	// probe is optional. When present, step 3 asks the card whether nested can
	// work before spending minutes on it.
	probe *NonceProbeService
	// cloud is optional. When present, step 1 starts from the keys the per-UID
	// service already knows about this card, which is PCR532's fast path.
	cloud *CloudKeyService
}

// SetCloudKeys attaches the per-UID cloud key service.
func (s *KeyRecoveryService) SetCloudKeys(cloud *CloudKeyService) { s.cloud = cloud }

// SetNonceProbe attaches the nonce probe used to gate the nested step. A nil
// probe simply disables the gate.
func (s *KeyRecoveryService) SetNonceProbe(probe *NonceProbeService) { s.probe = probe }

func NewKeyRecoveryService(scanner *KeyScanService, store *keys.Store, mfcuk *MFCUKPipelineService, mfoc *MFoCService, hardnested *HardnestedService, reader *DumpService) *KeyRecoveryService {
	return &KeyRecoveryService{scanner: scanner, keys: store, mfcuk: mfcuk, mfoc: mfoc, hardnested: hardnested, reader: reader}
}

func (s *KeyRecoveryService) Run(ctx context.Context, request KeyRecoveryRequest, emit func(KeyRecoveryEvent)) (KeyRecoveryResult, error) {
	request.Card = request.Card.Clone()
	result := KeyRecoveryResult{Card: request.Card.Clone(), Steps: newKeyRecoverySteps()}
	if ctx == nil || s == nil || s.scanner == nil || s.keys == nil || s.reader == nil {
		return failKeyRecovery(result, 1, KeyRecoveryCommonKeys, errors.New("密钥恢复服务未配置"))
	}
	if !request.Authorized {
		return failKeyRecovery(result, 1, KeyRecoveryCommonKeys, errors.New("必须确认卡片已获授权"))
	}
	layout, err := layoutForCard(request.Card)
	if err != nil {
		return failKeyRecovery(result, 1, KeyRecoveryCommonKeys, errors.New("仅支持 MIFARE Classic 1K/4K"))
	}
	result.TotalSectors, _ = layout.SectorCount()
	emitter := keyRecoveryEmitter(emit)

	cloudKeys := request.CloudKeys
	cloudLimit := request.CloudLimit
	updateRecoveryStep(&result, emitter, 1, KeyRecoveryRunning, 0, false, "第 1/5 步：扫描历史记录、用户字典和常见密钥")
	// PCR532's fastest path first: ask the per-UID service, then verify whatever
	// it returns against this very card before trusting any of it.
	if s.cloud != nil {
		emitter(KeyRecoveryEvent{Step: 1, Stage: KeyRecoveryCommonKeys, Status: KeyRecoveryRunning, Message: "第 1/5 步：正在查询云端密钥库"})
		lookup, lookupErr := s.cloud.Lookup(ctx, request.Card)
		if lookupErr != nil {
			emitter(KeyRecoveryEvent{Step: 1, Stage: KeyRecoveryCommonKeys, Status: KeyRecoveryRunning,
				Message: "云端密钥查询失败，继续用本地字典：" + lookupErr.Error()})
		} else {
			emitter(KeyRecoveryEvent{Step: 1, Stage: KeyRecoveryCommonKeys, Status: KeyRecoveryRunning, Message: lookup.Message})
			result.CloudAPIKeys = len(lookup.Keys)
			if dictionary := lookup.Dictionary(); dictionary != nil {
				cloudKeys = dictionary
				cloudLimit = len(lookup.Keys)
			}
		}
	}
	result.Scan, err = s.scanner.Scan(ctx, KeyScanRequest{
		Card:       request.Card,
		CloudKeys:  cloudKeys,
		CloudLimit: cloudLimit,
		CloudSlots: request.CloudSlots,
		TimeBudget: request.ScanBudget,
	}, func(progress KeyScanProgress) {
		emitter(KeyRecoveryEvent{
			Step: 1, Stage: KeyRecoveryCommonKeys, Status: KeyRecoveryRunning,
			Progress: recoveryScanProgress(layout, progress.Sector, progress.KeyType),
			Message:  scanStepMessage(progress),
			Sector:   progress.Sector, KeyType: progress.KeyType, KeyTypeSet: true,
			Attempted: progress.Attempted, Found: progress.Found,
		})
	})
	if err != nil {
		return failAndEmitKeyRecovery(result, emitter, 1, KeyRecoveryCommonKeys, err)
	}
	refreshRecoveryCoverage(&result, s.keys, layout)
	stepOneMessage := fmt.Sprintf("第 1/5 步完成：%d/%d 个扇区已有可验证密钥", result.CoveredSectors, result.TotalSectors)
	if result.Scan.NeedsAttack {
		stepOneMessage += "（核心字典全部未命中，已跳过扩展字典，直接转入攻击）"
	}
	updateRecoveryStep(&result, emitter, 1, KeyRecoveryCompleted, 20, false, stepOneMessage)

	var nestedErr error
	if result.CoveredSectors == 0 {
		if s.mfcuk == nil || !nfc.SupportsDarkside(request.Card) || !device.CapabilitiesFor(request.Device).Darkside {
			reason := errors.New("没有可用种子密钥，且当前卡片或读卡器不能运行 Darkside")
			return failAndEmitKeyRecovery(result, emitter, 2, KeyRecoveryDarkside, reason)
		}
		darksideTimeout := request.DarksideTimeout
		if darksideTimeout <= 0 {
			darksideTimeout = defaultRecoveryDarksideTimeout
		}
		nestedTimeout := request.NestedTimeout
		if nestedTimeout <= 0 {
			nestedTimeout = defaultRecoveryNestedTimeout
		}
		updateRecoveryStep(&result, emitter, 2, KeyRecoveryRunning, 0, true, fmt.Sprintf("第 2/5 步：Darkside 正在获取第一把密钥，最长运行 %s", darksideTimeout))
		pipelineCtx, cancelPipeline := context.WithCancel(ctx)
		defer cancelPipeline()
		pipelineTracker := NewNonceDistanceTracker(0, 0)
		pipelineDistanceTrip := false
		result.MFCUK, err = s.mfcuk.Run(pipelineCtx, MFCUKPipelineRequest{
			TaskID: request.TaskID + "-darkside", Card: request.Card, Device: request.Device, Authorized: true,
			Timeout: darksideTimeout + nestedTimeout + 5*time.Minute, MFCUKTimeout: darksideTimeout,
			MFoCTimeout: nestedTimeout, TemporaryPolicy: request.TemporaryPolicy,
		}, func(event attack.AttackEvent) {
			if !pipelineDistanceTrip && event.Engine == "mfoc" && pipelineTracker.Observe(event.Data) {
				pipelineDistanceTrip = true
				emitter(KeyRecoveryEvent{
					Step: 3, Stage: KeyRecoveryNested, Status: KeyRecoveryRunning,
					Message: "第 3/5 步：" + pipelineTracker.Reason(),
				})
				cancelPipeline()
			}
			step, stage := 2, KeyRecoveryDarkside
			if event.Engine == "mfoc" || event.State == attack.StateMFoCStage {
				step, stage = 3, KeyRecoveryNested
				if result.Steps[2].Status == KeyRecoveryPending {
					updateRecoveryStep(&result, emitter, 2, KeyRecoveryCompleted, 40, false, "第 2/5 步完成：Darkside 种子密钥已通过 libnfc 验证")
					result.Steps[2].Status = KeyRecoveryRunning
				}
			}
			copy := event
			emitter(KeyRecoveryEvent{Step: step, Stage: stage, Status: KeyRecoveryRunning, Indeterminate: true, Message: fmt.Sprintf("第 %d/5 步：%s", step, event.Message), Attack: &copy})
		})
		refreshRecoveryCoverage(&result, s.keys, layout)
		if result.CoveredSectors == 0 {
			return failAndEmitKeyRecovery(result, emitter, 2, KeyRecoveryDarkside, errOr(err, errors.New("Darkside 未能获得通过 libnfc 验证的种子密钥")))
		}
		if pipelineDistanceTrip && result.CoveredSectors > 0 {
			// The watchdog stopped mfoc because the card cannot be nested; the
			// seed key from Darkside stands, so let Hardnested take over.
			err = nil
		}
		if err != nil && isRecoveryCancellation(err) {
			step, stage := 2, KeyRecoveryDarkside
			if result.Steps[2].Status != KeyRecoveryPending {
				step, stage = 3, KeyRecoveryNested
			}
			return failAndEmitKeyRecovery(result, emitter, step, stage, err)
		}
		if result.Steps[1].Status != KeyRecoveryCompleted {
			updateRecoveryStep(&result, emitter, 2, KeyRecoveryCompleted, 40, false, "第 2/5 步完成：Darkside 种子密钥已通过 libnfc 验证")
		}
		if err != nil {
			nestedErr = err
			updateRecoveryStep(&result, emitter, 3, KeyRecoveryFailed, 60, false, "第 3/5 步失败："+err.Error())
		} else {
			updateRecoveryStep(&result, emitter, 3, KeyRecoveryCompleted, 60, false, "第 3/5 步完成：Nested 已返回并复验结果")
		}
	} else {
		updateRecoveryStep(&result, emitter, 2, KeyRecoverySkipped, 40, false, "第 2/5 步跳过：已经有通过验证的种子密钥")
		if result.CoveredSectors == result.TotalSectors {
			updateRecoveryStep(&result, emitter, 3, KeyRecoverySkipped, 60, false, "第 3/5 步跳过：每个扇区都已有可验证密钥")
		} else if s.mfoc == nil || !device.CapabilitiesFor(request.Device).Nested {
			nestedErr = errors.New("当前读卡器未启用 Nested 或 MFOC 不可用")
			updateRecoveryStep(&result, emitter, 3, KeyRecoveryUnavailable, 60, false, "第 3/5 步不可用："+nestedErr.Error())
		} else if skipNested, gateMessage := s.nonceGate(ctx, request, layout); skipNested {
			// The card's PRNG advances too far between authentications for nested
			// to have any chance. Saying so up front is what PCR532 does, and it
			// saves the minutes mfoc would spend proving it again.
			nestedErr = nil
			updateRecoveryStep(&result, emitter, 3, KeyRecoverySkipped, 60, false, "第 3/5 步跳过："+gateMessage)
		} else {
			if gateMessage != "" {
				emitter(KeyRecoveryEvent{Step: 3, Stage: KeyRecoveryNested, Status: KeyRecoveryRunning, Message: "第 3/5 步：" + gateMessage})
			}
			nestedTimeout := request.NestedTimeout
			if nestedTimeout <= 0 {
				nestedTimeout = defaultRecoveryNestedTimeout
			}
			updateRecoveryStep(&result, emitter, 3, KeyRecoveryRunning, 0, true, fmt.Sprintf("第 3/5 步：Nested 正在恢复剩余密钥，最长运行 %s", nestedTimeout))
			nestedCtx, cancelNested := context.WithCancel(ctx)
			defer cancelNested()
			nestedTracker := NewNonceDistanceTracker(0, 0)
			nestedDistanceTrip := false
			result.MFoC, nestedErr = s.mfoc.Run(nestedCtx, MFoCRequest{
				TaskID: request.TaskID + "-nested", Card: request.Card, Device: request.Device, Authorized: true,
				Timeout: nestedTimeout, TemporaryPolicy: request.TemporaryPolicy,
			}, func(event attack.AttackEvent) {
				if !nestedDistanceTrip && nestedTracker.Observe(event.Data) {
					nestedDistanceTrip = true
					emitter(KeyRecoveryEvent{Step: 3, Stage: KeyRecoveryNested, Status: KeyRecoveryRunning, Message: "第 3/5 步：" + nestedTracker.Reason()})
					cancelNested()
				}
				copy := event
				emitter(KeyRecoveryEvent{Step: 3, Stage: KeyRecoveryNested, Status: KeyRecoveryRunning, Indeterminate: true, Message: "第 3/5 步：" + event.Message, Attack: &copy})
			})
			if nestedDistanceTrip {
				// Not a failure: the card simply cannot be nested, so the flow
				// must fall through to Hardnested with the keys it already has.
				nestedErr = nil
				updateRecoveryStep(&result, emitter, 3, KeyRecoverySkipped, 60, false, "第 3/5 步跳过："+nestedTracker.Reason())
			} else if nestedErr != nil {
				if isRecoveryCancellation(nestedErr) {
					return failAndEmitKeyRecovery(result, emitter, 3, KeyRecoveryNested, nestedErr)
				}
				updateRecoveryStep(&result, emitter, 3, KeyRecoveryFailed, 60, false, "第 3/5 步失败："+nestedErr.Error())
			} else {
				updateRecoveryStep(&result, emitter, 3, KeyRecoveryCompleted, 60, false, "第 3/5 步完成：Nested 已返回并复验结果")
			}
		}
	}
	if nestedErr != nil && (keyRecoveryNestedRecoveryError(result) != nil || (!errors.Is(nestedErr, attack.ErrTimeout) && fatalCardOperation(nestedErr))) {
		return failAndEmitKeyRecovery(result, emitter, 3, KeyRecoveryNested, nestedErr)
	}

	refreshRecoveryCoverage(&result, s.keys, layout)
	if result.CoveredSectors == result.TotalSectors {
		updateRecoveryStep(&result, emitter, 4, KeyRecoverySkipped, 80, false, "第 4/5 步跳过：当前密钥覆盖已足够，无需 Hardnested")
	} else if s.hardnested == nil || !device.CapabilitiesFor(request.Device).Hardnested {
		message := "第 4/5 步不可用：当前读卡器未启用 Hardnested"
		updateRecoveryStep(&result, emitter, 4, KeyRecoveryUnavailable, 80, false, message)
		if nestedErr != nil {
			result.FailedStep, result.FailedStage, result.Reason = 3, KeyRecoveryNested, nestedErr.Error()
		} else {
			result.FailedStep, result.FailedStage, result.Reason = 4, KeyRecoveryHardnested, message
		}
	} else if availabilityErr := s.hardnested.Available(ctx); availabilityErr != nil {
		message := "第 4/5 步不可用：" + availabilityErr.Error()
		updateRecoveryStep(&result, emitter, 4, KeyRecoveryUnavailable, 80, false, message)
		if nestedErr != nil {
			result.FailedStep, result.FailedStage, result.Reason = 3, KeyRecoveryNested, nestedErr.Error()
		} else {
			result.FailedStep, result.FailedStage, result.Reason = 4, KeyRecoveryHardnested, message
		}
	} else {
		result.HardnestedAvailable = true
		hardnestedTimeout := request.HardnestedTimeout
		if hardnestedTimeout <= 0 {
			hardnestedTimeout = defaultRecoveryHardnestedTimeout
		}
		updateRecoveryStep(&result, emitter, 4, KeyRecoveryRunning, 0, true, fmt.Sprintf("第 4/5 步：Hardnested 正在恢复剩余密钥，最长运行 %s", hardnestedTimeout))
		var hardnestedErr error
		result.Hardnested, hardnestedErr = s.hardnested.Run(ctx, HardnestedRequest{
			TaskID: request.TaskID + "-hardnested", Card: request.Card, Device: request.Device, Authorized: true,
			Timeout: hardnestedTimeout, TemporaryPolicy: request.TemporaryPolicy,
		}, func(event attack.AttackEvent) {
			copy := event
			emitter(KeyRecoveryEvent{Step: 4, Stage: KeyRecoveryHardnested, Status: KeyRecoveryRunning, Indeterminate: true, Message: "第 4/5 步：" + event.Message, Attack: &copy})
		})
		refreshRecoveryCoverage(&result, s.keys, layout)
		if hardnestedErr != nil {
			if isRecoveryCancellation(hardnestedErr) {
				return failAndEmitKeyRecovery(result, emitter, 4, KeyRecoveryHardnested, hardnestedErr)
			}
			if result.Hardnested.External.RecoveryError != nil || (!errors.Is(hardnestedErr, attack.ErrTimeout) && fatalCardOperation(hardnestedErr)) {
				return failAndEmitKeyRecovery(result, emitter, 4, KeyRecoveryHardnested, hardnestedErr)
			}
			updateRecoveryStep(&result, emitter, 4, KeyRecoveryFailed, 80, false, "第 4/5 步失败："+hardnestedErr.Error())
			result.FailedStep, result.FailedStage, result.Reason = 4, KeyRecoveryHardnested, hardnestedErr.Error()
		} else {
			updateRecoveryStep(&result, emitter, 4, KeyRecoveryCompleted, 80, false, fmt.Sprintf("第 4/5 步完成：密钥覆盖 %d/%d 个扇区", result.CoveredSectors, result.TotalSectors))
			result.FailedStep, result.FailedStage, result.Reason = 0, "", ""
		}
	}

	updateRecoveryStep(&result, emitter, 5, KeyRecoveryRunning, 0, true, "第 5/5 步：使用已验证密钥逐扇区读取并确认实际可读性")
	result.Read, err = s.reader.ReadCard(ctx, DumpRequest{Card: request.Card, Device: request.Device, Keys: recoverySectorKeys(s.keys, request.Card, layout)})
	result.DumpComplete = result.Read.Complete()
	result.ReadableSectors = readableRecoverySectors(result.Read.Dump)
	refreshRecoveryCoverage(&result, s.keys, layout)
	if err != nil {
		return failAndEmitKeyRecovery(result, emitter, 5, KeyRecoveryReadiness, err)
	}
	if result.ReadableSectors == 0 {
		return failAndEmitKeyRecovery(result, emitter, 5, KeyRecoveryReadiness, errors.New("没有扇区通过实际读取验证"))
	}
	updateRecoveryStep(&result, emitter, 5, KeyRecoveryCompleted, 100, false, fmt.Sprintf("第 5/5 步完成：实际可读 %d/%d 个扇区", result.ReadableSectors, result.TotalSectors))
	if result.ReadableSectors == result.TotalSectors {
		result.Outcome = KeyRecoveryComplete
		result.FailedStep, result.FailedStage, result.Reason = 0, "", ""
	} else {
		result.Outcome = KeyRecoveryPartial
		if result.Reason == "" {
			result.FailedStep, result.FailedStage = 5, KeyRecoveryReadiness
			result.Reason = fmt.Sprintf("仍有 %d 个扇区无法读取", result.TotalSectors-result.ReadableSectors)
		}
	}
	return result, nil
}

func newKeyRecoverySteps() []KeyRecoveryStep {
	stages := []KeyRecoveryStage{KeyRecoveryCommonKeys, KeyRecoveryDarkside, KeyRecoveryNested, KeyRecoveryHardnested, KeyRecoveryReadiness}
	result := make([]KeyRecoveryStep, len(stages))
	for index, stage := range stages {
		result[index] = KeyRecoveryStep{Number: index + 1, Stage: stage, Label: recoveryStageLabel(stage), Status: KeyRecoveryPending}
	}
	return result
}

func updateRecoveryStep(result *KeyRecoveryResult, emit func(KeyRecoveryEvent), step int, status KeyRecoveryStepStatus, progress int, indeterminate bool, message string) {
	if step > 0 && step <= len(result.Steps) {
		result.Steps[step-1].Status = status
		result.Steps[step-1].Message = message
	}
	emit(KeyRecoveryEvent{Step: step, Stage: result.Steps[step-1].Stage, Status: status, Progress: progress, Indeterminate: indeterminate, Message: message})
}

func failAndEmitKeyRecovery(result KeyRecoveryResult, emit func(KeyRecoveryEvent), step int, stage KeyRecoveryStage, cause error) (KeyRecoveryResult, error) {
	result.Outcome, result.FailedStep, result.FailedStage, result.Reason = KeyRecoveryFailure, step, stage, cause.Error()
	if step > 0 && step <= len(result.Steps) {
		result.Steps[step-1].Status = KeyRecoveryFailed
		result.Steps[step-1].Message = cause.Error()
	}
	emit(KeyRecoveryEvent{Step: step, Stage: stage, Status: KeyRecoveryFailed, Progress: (step - 1) * 20, Message: fmt.Sprintf("第 %d/5 步失败：%v", step, cause)})
	return result, &KeyRecoveryError{Step: step, Stage: stage, Cause: cause}
}

func failKeyRecovery(result KeyRecoveryResult, step int, stage KeyRecoveryStage, cause error) (KeyRecoveryResult, error) {
	return failAndEmitKeyRecovery(result, func(KeyRecoveryEvent) {}, step, stage, cause)
}

func keyRecoveryEmitter(emit func(KeyRecoveryEvent)) func(KeyRecoveryEvent) {
	if emit == nil {
		return func(KeyRecoveryEvent) {}
	}
	return emit
}

func refreshRecoveryCoverage(result *KeyRecoveryResult, store *keys.Store, layout mifare.Layout) {
	sectors, _ := layout.SectorCount()
	covered := make(map[int]struct{}, sectors)
	matches := store.Verified(keys.CardID(result.Card))
	for _, match := range matches {
		if match.Sector >= 0 && match.Sector < sectors {
			covered[match.Sector] = struct{}{}
		}
	}
	result.VerifiedKeySlots = len(matches)
	result.CoveredSectors = len(covered)
}

func recoverySectorKeys(store *keys.Store, card nfc.CardInfo, layout mifare.Layout) []SectorKeys {
	sectors, _ := layout.SectorCount()
	result := make([]SectorKeys, sectors)
	for sector := range result {
		result[sector].Sector = sector
	}
	for _, match := range store.Verified(keys.CardID(card)) {
		if match.Sector < 0 || match.Sector >= sectors {
			continue
		}
		record, exists := store.Record(match.KeyID)
		if !exists {
			continue
		}
		key := record.Value
		if match.KeyType == nfc.KeyTypeA {
			result[match.Sector].KeyA = &key
		} else {
			result[match.Sector].KeyB = &key
		}
	}
	return result
}

func readableRecoverySectors(image mifare.Dump) int {
	if !image.Layout.Valid() {
		return 0
	}
	sectors, _ := image.Layout.SectorCount()
	readable := 0
	for sector := 0; sector < sectors; sector++ {
		first, _ := image.Layout.FirstBlock(sector)
		count, _ := image.Layout.BlocksInSector(sector)
		complete := true
		for block := first; block < first+count; block++ {
			trailer, _ := image.Layout.IsTrailer(block)
			if trailer {
				complete = complete && image.Blocks[block].KnownMask&0x03c0 == 0x03c0
			} else {
				complete = complete && image.Blocks[block].KnownMask == mifare.AllBytesKnown
			}
		}
		if complete {
			readable++
		}
	}
	return readable
}

func recoveryScanProgress(layout mifare.Layout, sector int, keyType nfc.KeyType) int {
	sectors, _ := layout.SectorCount()
	slot := sector * 2
	if keyType == nfc.KeyTypeB {
		slot++
	}
	return (slot + 1) * 20 / (sectors * 2)
}

func recoveryStageLabel(stage KeyRecoveryStage) string {
	switch stage {
	case KeyRecoveryCommonKeys:
		return "扫描常见密钥"
	case KeyRecoveryDarkside:
		return "Darkside 获取种子"
	case KeyRecoveryNested:
		return "Nested 恢复剩余密钥"
	case KeyRecoveryHardnested:
		return "Hardnested 恢复"
	case KeyRecoveryReadiness:
		return "实际读取验证"
	default:
		return string(stage)
	}
}

func recoveryKeyTypeName(keyType nfc.KeyType) string {
	if keyType == nfc.KeyTypeB {
		return "B"
	}
	return "A"
}

func errOr(value, fallback error) error {
	if value != nil {
		return value
	}
	return fallback
}

func isRecoveryCancellation(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, nfc.ErrCanceled) || errors.Is(err, attack.ErrCancelled)
}

func keyRecoveryNestedRecoveryError(result KeyRecoveryResult) error {
	if result.MFoC.External.RecoveryError != nil {
		return result.MFoC.External.RecoveryError
	}
	return result.MFCUK.MFoC.External.RecoveryError
}

// keyScanPhaseName renders the dictionary tier shown to the user.
func keyScanPhaseName(phase string) string {
	switch phase {
	case KeyScanPhaseCloud:
		return "云字典"
	case KeyScanPhaseExtended:
		return "扩展字典"
	case KeyScanPhaseCore:
		return "内置字典"
	default:
		return "字典"
	}
}

// scanStepMessage renders step 1 progress, including the cloud dictionary index
// so a long dictionary pass visibly moves instead of looking stuck.
func scanStepMessage(progress KeyScanProgress) string {
	if progress.CloudLimit > 0 {
		return fmt.Sprintf("第 1/5 步（%s %d/%d）：Sector %d Key %s，已尝试 %d，已找到 %d",
			keyScanPhaseName(progress.Phase), progress.CloudIndex, progress.CloudLimit,
			progress.Sector, recoveryKeyTypeName(progress.KeyType), progress.Attempted, progress.Found)
	}
	return fmt.Sprintf("第 1/5 步（%s）：Sector %d Key %s，已尝试 %d，已找到 %d",
		keyScanPhaseName(progress.Phase), progress.Sector, recoveryKeyTypeName(progress.KeyType), progress.Attempted, progress.Found)
}

// nonceGate probes the card with a key we already hold and reports whether the
// nested step is worth attempting. A reader that cannot speak the raw Crypto1
// dialogue simply does not gate anything: the flow behaves exactly as before.
func (s *KeyRecoveryService) nonceGate(ctx context.Context, request KeyRecoveryRequest, layout mifare.Layout) (bool, string) {
	if s.probe == nil {
		return false, ""
	}
	key, keyType, block, ok := s.probeSeedKey(request.Card, layout)
	if !ok {
		return false, ""
	}
	result, err := s.probe.Probe(ctx, NonceProbeRequest{Key: key, KeyType: keyType, Block: block, Samples: 3})
	if err != nil {
		if errors.Is(err, ErrNonceProbeUnsupported) {
			return false, ""
		}
		return false, "nonce 探测失败，继续按原流程执行：" + err.Error()
	}
	if result.Attempts == 0 {
		return false, ""
	}
	if NestedFeasible(result) {
		return false, describeProbe(result) + "，Nested 可行"
	}
	return true, describeProbe(result) + "，远超嵌套搜索窗口，转入 Hardnested"
}

// probeSeedKey picks the first verified key we already hold, which is what the
// probe needs to open a Crypto1 dialogue at all.
func (s *KeyRecoveryService) probeSeedKey(card nfc.CardInfo, layout mifare.Layout) (nfc.Key, nfc.KeyType, byte, bool) {
	if s.keys == nil {
		return nfc.Key{}, nfc.KeyTypeA, 0, false
	}
	for _, sectorKeys := range recoverySectorKeys(s.keys, card, layout) {
		trailer, err := layout.TrailerBlock(sectorKeys.Sector)
		if err != nil {
			continue
		}
		if sectorKeys.KeyA != nil {
			return *sectorKeys.KeyA, nfc.KeyTypeA, byte(trailer), true
		}
		if sectorKeys.KeyB != nil {
			return *sectorKeys.KeyB, nfc.KeyTypeB, byte(trailer), true
		}
	}
	return nfc.Key{}, nfc.KeyTypeA, 0, false
}
