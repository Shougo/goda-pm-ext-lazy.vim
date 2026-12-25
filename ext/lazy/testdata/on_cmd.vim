" The first use of a lazy command and of a lazy Lua module: the errors
" (v:errors) are written to $GODA_PM_TEST_RESULT.

function s:plugin(name, lines) abort
  const rtp = tempname()
  call mkdir(rtp .. '/plugin', 'p')
  call writefile(a:lines, rtp .. '/plugin/' .. a:name .. '.vim')
  return #{name: a:name, rtp: rtp, path: rtp, sourced: v:false, merged: v:false}
endfunction

" What the command defined by {define} is given, run as {cmd} the first time.
function s:run(define, cmd) abort
  let p = s:plugin('cmd', ['command! ' .. a:define
        \ .. ' Lazy let g:got = [<line1>, <line2>, <count>, <q-args>]'])
  let p.on_cmd = 'Lazy'
  let g:goda_pm = #{settings: {}, state: #{plugins: #{cmd: p}, multiple_hooks: []}}
  unlet! g:goda_pm#ext#lazy#index
  for line in goda_pm#ext#lazy#_generate_dummy_commands(p).stateLines
    execute line
  endfor
  let g:got = []
  call cursor(2, 1)
  execute a:cmd
  delcommand Lazy
  return g:got
endfunction

function s:test() abort
  call setline(1, range(1, 9))
  call assert_equal([2, 2, -1, 'a b'], s:run('-range -nargs=*', 'Lazy a b'))
  call assert_equal([5, 5, 5, ''], s:run('-range -nargs=*', '5Lazy'))
  call assert_equal([3, 5, 5, ''], s:run('-range -nargs=*', '3,5Lazy'))
  call assert_equal([1, 9, -1, ''], s:run('-range=% -nargs=*', 'Lazy'))
  call assert_equal([2, 2, 2, ''], s:run('-range=% -nargs=*', '.Lazy'))
  call assert_equal(4, s:run('-count=1 -nargs=*', '4Lazy')[2])
  " (No range allowed: without it.)
  call assert_equal('x', s:run('-nargs=*', '4Lazy x')[3])

  " on_lua: a submodule is found by its root.
  let p = s:plugin('lua', ['let g:lua_sourced = 1'])
  let p.on_lua = 'mod.sub'
  let g:goda_pm = #{settings: {}, state: #{plugins: #{lua: p}, multiple_hooks: []}}
  let g:goda_pm#ext#_called_lua = {}
  unlet! g:goda_pm#ext#lazy#index
  call goda_pm#ext#lazy#_on_lua('mod.sub', 'mod')
  call assert_equal(1, get(g:, 'lua_sourced'))

  " A command of no plugin (a typo) and a module of none: nothing is loaded.
  let p = s:plugin('other', ['let g:other_sourced = 1'])
  let g:goda_pm = #{settings: {}, state: #{plugins: #{other: p}, multiple_hooks: []}}
  unlet! g:goda_pm#ext#lazy#index
  call goda_pm#ext#lazy#_on_pre_cmd('Typo')
  call assert_equal(0, get(g:, 'other_sourced'))
  call goda_pm#ext#lazy#_on_lua('none', 'none')
  call assert_equal(0, get(g:, 'other_sourced'))
endfunction

try
  call s:test()
catch
  call add(v:errors, v:exception .. ' ' .. v:throwpoint)
endtry
call writefile(v:errors, $GODA_PM_TEST_RESULT)
qall!
