" The event of the lazy plugins is fired again after they are sourced only
" when they add autocommands for it: the errors (v:errors) are written to
" $GODA_PM_TEST_RESULT.

function s:plugin(name, lines) abort
  const rtp = tempname()
  call mkdir(rtp .. '/plugin', 'p')
  call writefile(a:lines, rtp .. '/plugin/' .. a:name .. '.vim')
  return #{name: a:name, rtp: rtp, path: rtp, sourced: v:false, merged: v:false}
endfunction

function s:test() abort
  let quiet = s:plugin('quiet', ['let g:quiet_sourced = 1'])
  let quiet.on_event = ['CursorHold']
  let loud = s:plugin('loud', [
        \   'autocmd CursorHoldI * let g:loud_fired += 1',
        \ ])
  let loud.on_event = ['CursorHoldI']
  let g:goda_pm = #{
        \   settings: {},
        \   state: #{plugins: #{quiet: quiet, loud: loud}, multiple_hooks: []},
        \ }

  let g:fired = #{CursorHold: 0, CursorHoldI: 0}
  autocmd CursorHold * let g:fired.CursorHold += 1
  autocmd CursorHoldI * let g:fired.CursorHoldI += 1
  let g:loud_fired = 0

  " quiet adds no CursorHold autocommand: CursorHold is not fired again.
  call goda_pm#ext#lazy#_on_event('CursorHold')
  call assert_equal(1, g:->get('quiet_sourced', 0))
  call assert_equal(0, g:fired.CursorHold)

  " loud adds one for CursorHoldI: CursorHoldI is fired again, for it.
  call goda_pm#ext#lazy#_on_event('CursorHoldI')
  call assert_equal(1, g:loud_fired)
  call assert_equal(1, g:fired.CursorHoldI)
endfunction

try
  call s:test()
catch
  call add(v:errors, v:exception .. ' ' .. v:throwpoint)
endtry
call writefile(v:errors, $GODA_PM_TEST_RESULT)
qall!
