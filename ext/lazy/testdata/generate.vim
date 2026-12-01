" The dummy commands, mappings and on_lua lines of the plugins, as
" goda_pm#ext#lazy#_generate_*() make them, and the lines run: the errors
" (v:errors) are written to $GODA_PM_TEST_RESULT.

function s:test() abort
  " on_cmd: the names of commands only.
  let p = #{name: 'cmd', on_cmd: ['Foo', 'bad-name', 'Bar']}
  let d = goda_pm#ext#lazy#_generate_dummy_commands(p)
  call assert_equal(['Foo', 'Bar'], d.dummys)
  call assert_equal(2, d.stateLines->len())
  call assert_match('^silent! command -complete=custom,goda_pm#ext#lazy#_dummy_complete'
        \ .. ' -bang -bar -range -nargs=\* Foo call goda_pm#ext#lazy#_on_cmd(''Foo'', ''cmd'', <q-args>,',
        \ d.stateLines[0])
  " A string is a command too.
  call assert_equal(['Baz'],
        \ goda_pm#ext#lazy#_generate_dummy_commands(#{name: 'c', on_cmd: 'Baz'}).dummys)
  " Those of the state already.
  let cached = #{name: 'c', dummy_commands: ['X'], dummy_command_state_lines: ['l']}
  call assert_equal(#{dummys: ['X'], stateLines: ['l']},
        \ goda_pm#ext#lazy#_generate_dummy_commands(cached))
  for line in d.stateLines
    execute line
  endfor
  call assert_equal(2, exists(':Foo'))
  call assert_equal(2, exists(':Bar'))

  " on_map: a string (modes n, x and o), a dict of modes, a list of
  " [modes, mappings...] and of strings.
  let p = #{name: 'map', on_map: '<Plug>(a)'}
  let d = goda_pm#ext#lazy#_generate_dummy_mappings(p)
  call assert_equal([['n', '<Plug>(a)'], ['x', '<Plug>(a)'], ['o', '<Plug>(a)']], d.dummys)
  call assert_equal(['n', 'x', 'o'], d.stateLines->mapnew({ _, l -> l[0] }))
  let p = #{name: 'map', on_map: #{ic: ['<Plug>(b)', '<Plug>(c)']}}
  call assert_equal([['i', '<Plug>(b)'], ['c', '<Plug>(b)'], ['i', '<Plug>(c)'], ['c', '<Plug>(c)']],
        \ goda_pm#ext#lazy#_generate_dummy_mappings(p).dummys)
  let p = #{name: 'map', on_map: [['nx', '<Plug>(d)', '<Plug>(e)'], '<Plug>(f)']}
  call assert_equal([['n', '<Plug>(d)'], ['x', '<Plug>(d)'], ['n', '<Plug>(e)'], ['x', '<Plug>(e)'],
        \ ['n', '<Plug>(f)'], ['x', '<Plug>(f)'], ['o', '<Plug>(f)']],
        \ goda_pm#ext#lazy#_generate_dummy_mappings(p).dummys)
  " <Plug>: those of the name of the plugin, with "_" for "-" too.
  let p = #{name: 'vim-foo-bar', on_map: '<Plug>'}
  call assert_equal(['<Plug>(foo-bar', '<Plug>(foo_bar'],
        \ goda_pm#ext#lazy#_generate_dummy_mappings(p).dummys
        \ ->mapnew({ _, v -> v[1] })->uniq())
  " The lines define the mappings, in each mode.
  let p = #{name: 'run', on_map: #{nxic: '<Plug>(run)'}}
  for line in goda_pm#ext#lazy#_generate_dummy_mappings(p).stateLines
    execute line
  endfor
  for [mode, head] in [['n', ':<C-U>call '], ['x', ':<C-U>call '],
        \ ['i', '<C-O>:call '], ['c', '<C-R>=']]
    call assert_equal(head .. "goda_pm#ext#lazy#_on_map('<Plug>(run)', 'run','"
          \ .. mode .. "')<CR>", maparg('<Plug>(run)', mode), mode)
  endfor

  " on_lua: the root of each module.
  call assert_equal(["let g:goda_pm#ext#_on_lua_plugins['mod'] = v:true",
        \ "let g:goda_pm#ext#_on_lua_plugins['other'] = v:true"],
        \ goda_pm#ext#lazy#_generate_on_lua(#{name: 'l', on_lua: ['mod.sub', 'other']}))
endfunction

try
  call s:test()
catch
  call add(v:errors, v:exception .. ' ' .. v:throwpoint)
endtry
call writefile(v:errors, $GODA_PM_TEST_RESULT)
qall!
