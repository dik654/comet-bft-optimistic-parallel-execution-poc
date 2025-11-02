package examples

// ❌ Tendermint ABCI 0.17 스타일 (레거시)
// 이 코드는 실제로 동작하지 않습니다 (참고용)

/*
import (
	abci "github.com/tendermint/tendermint/abci/types"
)

type TendermintApp struct {
	state map[string][]byte
	// 블록 처리 중 임시 상태
	tempState map[string][]byte
}

// BeginBlock: 블록 시작 시 호출 (1회)
func (app *TendermintApp) BeginBlock(req abci.RequestBeginBlock) abci.ResponseBeginBlock {
	// 블록 헤더 정보 저장
	app.currentHeight = req.Header.Height
	app.currentTime = req.Header.Time

	// 임시 상태 초기화
	app.tempState = make(map[string][]byte)

	return abci.ResponseBeginBlock{}
}

// DeliverTx: 트랜잭션마다 호출 (N회)
// ⚠️ 문제: 트랜잭션 하나씩만 받음 → 병렬 처리 불가능
func (app *TendermintApp) DeliverTx(req abci.RequestDeliverTx) abci.ResponseDeliverTx {
	// 트랜잭션 파싱
	tx := parseTx(req.Tx)

	// ❌ 다른 트랜잭션 정보를 모름
	// ❌ 병렬 처리 불가능
	// ❌ 재정렬 불가능

	// 트랜잭션 실행
	key := tx.Namespace + "|" + tx.Key
	app.tempState[key] = tx.Value

	return abci.ResponseDeliverTx{
		Code: 0,
		Data: nil,
		Log:  "success",
		Info: "",
		GasWanted: 1,
		GasUsed:   1,
		Events: []abci.Event{},
		Codespace: "",
	}
}

// EndBlock: 블록 종료 시 호출 (1회)
func (app *TendermintApp) EndBlock(req abci.RequestEndBlock) abci.ResponseEndBlock {
	// Validator 변경 등
	return abci.ResponseEndBlock{
		ValidatorUpdates: nil,
		ConsensusParamUpdates: nil,
		Events: []abci.Event{},
	}
}

// Commit: 상태 커밋 (1회)
func (app *TendermintApp) Commit() abci.ResponseCommit {
	// 임시 상태를 실제 상태로 커밋
	for k, v := range app.tempState {
		app.state[k] = v
	}

	// AppHash 계산
	hash := computeHash(app.state)

	return abci.ResponseCommit{
		Data: hash,
		RetainHeight: 0,
	}
}

// ⚠️ Tendermint의 한계점
//
// 1. RPC 호출 횟수: N+3
//    - BeginBlock: 1회
//    - DeliverTx: N회 (트랜잭션 개수만큼!)
//    - EndBlock: 1회
//    - Commit: 1회
//
// 2. 병렬 처리 불가능
//    - DeliverTx는 순차적으로 호출됨
//    - 트랜잭션 하나씩만 처리
//
// 3. 트랜잭션 재정렬 불가능
//    - Mempool에서 받은 순서대로 처리
//
// 4. 네트워크 오버헤드
//    - 각 DeliverTx마다 RPC 왕복 시간
//    - 10,000 트랜잭션 = 10,000번 RPC 호출
//
// 예시:
// 블록 1개 (10,000 트랜잭션)
// = RPC(BeginBlock) +
//   RPC(DeliverTx) × 10,000 +
//   RPC(EndBlock) +
//   RPC(Commit)
// = 10,003번 RPC 호출
//
// RPC 하나당 1ms 가정 시:
// = 10,003ms = 10초!
*/

// 실제 사용 예시 (의사코드)
func TendermintBlockProcessingExample() {
	/*
	// CometBFT 노드에서 호출하는 순서

	app := NewTendermintApp()

	// 1. 블록 시작
	app.BeginBlock(RequestBeginBlock{
		Header: Header{Height: 100, Time: now},
	})

	// 2. 트랜잭션 10,000개 순차 처리
	for i := 0; i < 10000; i++ {
		app.DeliverTx(RequestDeliverTx{
			Tx: transactions[i],
		})
	}

	// 3. 블록 종료
	app.EndBlock(RequestEndBlock{
		Height: 100,
	})

	// 4. 커밋
	app.Commit()

	// ⏱️ 총 10,003번의 RPC 호출!
	*/
}
