.data
    dizi1: .asciiz "proje"
    dizi2: .asciiz "bitti"
    ozel_dizi: .asciiz "."

    final_dizi: .space 20  

.text
main:
   
    la $a0, dizi1
    la $a1, final_dizi
    jal kopyala_dizge

    
    la $a0, dizi2
    la $a1, final_dizi
    jal kopyala_dizge

   
    la $a0, ozel_dizi
    la $a1, final_dizi
    jal kopyala_dizge

    
    li $v0, 4
    la $a0, final_dizi
    syscall

    
    li $v0, 10
    syscall



kopyala_dizge:
    move $t0, $a0 
    move $t1, $a1  

kopya_dongusu:
    lb $t2, 0($t0)      
    sb $t2, 0($t1)      

    beqz $t2, kopya_sonu  

    addi $t0, $t0, 1     
    addi $t1, $t1, 1     
    j kopya_dongusu     

kopya_sonu:
    sb $zero, 0($t1)   
    jr $ra               
