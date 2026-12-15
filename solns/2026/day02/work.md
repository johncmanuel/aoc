pattern: roygbv
program: vbgyor

start:
roygbv roygbv
^ start

program: v

roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv
     ^ robot travels 5

program: b

roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv
           ^ robot travels 5 

program: g

roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv
                 ^ robot travels 5

program: y

roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv
                       ^ robot travels 5

program: o

roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv
                             ^ robot travels 5
program: r
curr = o, wp = r

roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv roygbv
                                   ^ robot travels 5

note `start` is index based on `pattern` not the program
```
curr o wp r start 1
break after 0 times
curr r dst travelled 0
```

PROBLEM WAS `idx = 0`!!!1 IT SHOULD BE `idx = start`
