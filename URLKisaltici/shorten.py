import string
from random import randint

def createId():
    chars = string.printable[:62]
    id = ""
    for i in range(6):
        id += chars[randint(0, 61)]
    return id