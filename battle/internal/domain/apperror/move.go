package apperror

import "errors"

var ErrMoveNotFound = errors.New("move not found")

// ErrMoveNotSelectable は選択可能な技（PP 切れ・かなしばり・アンコール等で選べない技を除く）以外を選んだときのエラー。
var ErrMoveNotSelectable = errors.New("move not selectable")
