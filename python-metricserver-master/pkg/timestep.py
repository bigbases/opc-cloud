def decideTimestep(val:float) :
    if val < 0.1 :
        return 30 
    if 0.1 <= val < 0.4 :
        return 10
    else :
        return 1