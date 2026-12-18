// Package premove は pre_move フェーズの手順（wiki「技の成功判定」の各項目）を提供する。
//
// 判定順は以下の wiki に従う。手順のファイル名は内容で付け、wiki の項目番号はコメントに残す。
// https://wiki.pokemonwiki.com/wiki/%E3%82%BF%E3%83%BC%E3%83%B3#%E6%8A%80%E3%81%AE%E6%88%90%E5%8A%9F%E5%88%A4%E5%AE%9A
//
// 各手順のインスタンスは全バトルで共有されるため、構造体にバトルごとの状態を持たせないこと。
package premove

import "pob/battle/internal/domain/phase"

// Steps は wiki「技の成功判定」の順に並べた pre_move の手順を返す。
// プロセス起動時に1回だけ呼び、Registry.AddPreMoveStep で登録する。
//
// 予定している手順（wiki 項目番号）:
//
//	3     行動の失敗（ねむり/こおり・ひるみ・アンコール・かなしばり・こんらん自傷・まひ）
//	10    技のタイプ変更（Spec の作成）
//	12    PP 消費・最後に使った技の記録
//	38    特性による無効化（もらいび等）
//	39    タイプ相性による無効化
//	55    命中判定
func Steps() []phase.PreMoveStep {
	return []phase.PreMoveStep{
		NewLegacy(), // 暫定: 移行前の処理一式（3 行動の失敗・Spec の作成）。項目ごとの手順に分割したら削除
	}
}
