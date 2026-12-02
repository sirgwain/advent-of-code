//go:build arm64 && !purego

#include "textflag.h"
// func solve(input []byte) (s1r int, s2r int)
//
// args:
//  input+0(FP) = data pointer
//  input+8(FP) = length
//  input+16(FP) = capacity
//
// return:
//  s1+24(FP)
//  s2+32(FP)
//
// registers:
// note R16,R17 are scratch that could be blown away by CALLs
// R18, R27+ are reserved
#define ptr         R0  // input pointer
#define n           R1  // remaining input bytes to parse
#define b           R2  // current byte from input
#define s1r         R3  // s1 accumulator
#define s2r         R4  // s2 accumulator
#define num         R5  
#define n1          R6  
#define n2          R7  
#define n3          R8  
#define cn1         R9  
#define cn2         R10  
#define cn3         R11 
#define pCounts     R12 
#define j           R13
#define count       R14 // current count
#define pEnd        R15
#define digit2      R22 
#define digit3      R23 
#define k10         R24 // constant 10 value for MADD atoi calls
#define tmp         R16

// Local arrays at hardware SP offsets, above the saved link register.
#define COUNTS       8    // [1024]byte

TEXT ·solve(SB), 0, $1032-40
    // load the input slice
    MOVD input_base+0(FP), ptr // ptr = input
    MOVD input_len+8(FP), n    // n = len(input)

    // init counters
    MOVD ZR, n1
    MOVD ZR, n2
    MOVD ZR, n3
    MOVD ZR, cn1
    MOVD ZR, cn2
    MOVD ZR, cn3
    MOVD $10, k10

    // zero out the counts stack array
    ADD $COUNTS, RSP, pCounts
    MOVD pCounts, tmp
    MOVD $16, j // loop 1024/64 times to clean the whole array
clear:
    // clear(counts[:])
    // store zero register twice, then increment pCounts by 16
    // do this 4 times to clear 64 bytes, then decrement the counter and loop
    STP.P (ZR, ZR), 16(tmp)
    STP.P (ZR, ZR), 16(tmp)
    STP.P (ZR, ZR), 16(tmp)
    STP.P (ZR, ZR), 16(tmp)
    SUBS $1, j, j
    BNE clear

loop:
    CBZ n, part1 // compare-branch-zero if n is down to 0, we are done with the loop

    MOVD ZR, num // set num == 0 for each read

    // Read 3 bytes, one at a time, convert it to a number
    MOVBU (ptr), num // num = input[0]
    MOVBU 1(ptr), digit2 // digit2 = input[1]
    MOVBU 2(ptr), digit3 // digit3 = input[2]
    MADD k10, digit2, num, num // num = 10*num + digit2
    MADD k10, digit3, num, num // num = 10*num + digit3
    SUB $5328, num, num // num -= 111 - '0'
    
    ADD $4, ptr // input = input[4:]
    SUB $4, n, n // n-=4 (skip the newline) 
    
    // increment the count in the stack array
    MOVBU (pCounts)(num), count
    ADD $1, count, count
    MOVB count, (pCounts)(num) // *pCounts = *pCounts++

checkCount1:
    CMP count, cn1
    BHS checkCount2 // if cn1 >= count goto checkCount2
    MOVD count, cn1
    MOVD n2, n3 // n3 = n2
    MOVD n1, n2 // n2 = n1
    MOVD num, n1 // n1 = num
    B loop

checkCount2:
    CMP count, cn2
    BHS checkCount3 // if cn2 >= count goto checkCount3
    MOVD count, cn2
    MOVD n2, n3 // n3 = n2
    MOVD num, n2 // n2 = num
    B loop

checkCount3:
    CMP count, cn3
    BHS loop // if cn3 >= count goto loop
    MOVD count, cn3
    MOVD num, n3 // n3 = num

    B loop

part1:
    MUL n1, n2, s1r
    MUL n3, s1r, s1r // s1 = n1 * n2 * n3

    // setup part 2
    ADD $1024, pCounts, pEnd
    MOVD ZR, n1
    MOVD ZR, n2
    MOVD ZR, n3
    MOVD $-1, num
    MOVD $255, cn1
    MOVD $255, cn2
    MOVD $255, cn3

loop2:
    // loop over all counts until the end
    CMP pCounts, pEnd
    BEQ part2
    MOVBU.P 1(pCounts), count // count = *pCounts++
    ADD $1, num, num // num++
    CMP ZR, count
    BEQ loop2

checkLowCount1:
    CMP count, cn1
    BLS checkLowCount2 // if cn1 <= count goto checkLowCount2
    MOVD count, cn1
    MOVD n2, n3 // n3 = n2
    MOVD n1, n2 // n2 = n1
    MOVD num, n1 // n1 = num
    B loop2

checkLowCount2:
    CMP count, cn2
    BLS checkLowCount3 // if cn2 <= count goto checkLowCount3
    MOVD count, cn2
    MOVD n2, n3 // n3 = n2
    MOVD num, n2 // n2 = num
    B loop2

checkLowCount3:
    CMP count, cn3
    BLS loop2 // if cn3 <= count goto loop2
    MOVD count, cn3
    MOVD num, n3 // n3 = num

    B loop2

part2:
    MUL n1, n2, s2r
    MUL n3, s2r, s2r // s1 = n1 * n2 * n3

done:
    MOVD s1r, s1+24(FP)
    MOVD s2r, s2+32(FP)
    RET
    