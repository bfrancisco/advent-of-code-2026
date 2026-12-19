# let's use python for this problem to avoid headaches
# part 2. dynamic programming. we're capped at only 4-digit numbers

import sys
sys.setrecursionlimit(10**5)

DEBUG = False

def Appnd(cur, A):
    ret = A if cur == 0 else cur*10+A
    if DEBUG:
        print(f"[{A}]", end='')
    return ret
    
def Mul(cur, A):
    ret = cur*A
    if DEBUG:
        print(f"[*{A}]", end='')
    return ret 

def Div(cur, A):
    ret = cur//A
    if DEBUG:
        print(f"[/{A}]", end='')

    return ret

def Rplce(cur, A, B):
    s = str(cur)
    out = ""
    for num in s:
        out += str(B) if num == str(A) else num
    ret = int(out)
    if DEBUG:
        print(f"[{A}->{B}]", end='')

    return ret

def Oct(cur):
    ret = int(oct(cur)[2:])
    if DEBUG:
        print(f"[oct]", end='')

    return ret

def Bksp(cur):
    ret = 0 if cur <= 9 else int(str(cur)[:-1])
    if DEBUG:
        print(f"[bksp]", end='')
        
    return ret


bttns = [
    ("Rplce", [1, 9]),
    ("Appnd", 5),
    ("Div", 3),
    ("Rplce", [0, 1]),
    ("Oct", 0),
    ("Appnd", 9),
    ("Mul", 7),
    ("Bksp", 0),
    ("Mul", 9)
]

# sample input
# bttns = [
#     ("Appnd", 9),
#     ("Mul", 9),
#     ("Div", 2),
#     ("Rplce", [1, 9]),
#     ("Oct", 0),
#     ("Bksp", 0),
# ]

numbers = set()

def rec(cur, depth):
    if cur in numbers or len(str(cur)) > 4 or depth > 10000:
        return
    numbers.add(cur)
    if DEBUG: print("\n", cur, depth,"\n")
    
    for b, v in bttns:
        if b == "Rplce":
            rec(Rplce(cur, v[0], v[1]), depth+1)
        elif b == "Appnd":
            rec(Appnd(cur, v), depth+1)
        elif b == "Div":
            rec(Div(cur, v), depth+1)
        elif b == "Oct":
            rec(Oct(cur), depth+1) 
        elif b == "Mul":
            rec(Mul(cur, v), depth+1)
        elif b == "Bksp":
            rec(Bksp(cur), depth+1)
            

if __name__ == "__main__":
    rec(0, 0)
    # print(*numbers, sep='\n')
    # diff = set(list(range(1000)))
    # for x in numbers:
    #     diff.remove(x)
    # print(*diff)

    print(sum(list(numbers)))


