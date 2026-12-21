<?php
require __DIR__.'/v14.php';
function run($t,$n,$seed,$w){
    $rev=array_flip($w);
    $a=[];
    for($i=0;$i<$n;$i++){$seed=$seed*48271%2147483647;$a[]=$w[$seed%32];}
    $s=0;
    if($t==4){for($i=0;$i<$n;$i+=17)$a[$i]^=4;foreach($a as $x)$s+=!isset($rev[$x]);return $s;}
    if($t==5){foreach($a as $x){$v=($rev[$x]^16)-16;$s+=$v*$v;}return $s;}
    if($t==6){for($i=0;$i<$n;$i++)$s+=$i*$i;return $s;}
    $h=array_fill(0,32,0);
    foreach($a as $x)$h[$rev[$x]]++;
    if($t==2){for($i=0;$i<16;$i++)$s+=$h[$i]*$h[31-$i];return $s;}
    $ones=array_fill(0,14,0);
    foreach($w as $i=>$v)for($j=0;$j<14;$j++)$ones[$j]+=(($v>>$j)&1)*$h[$i];
    if($t==1){foreach($ones as $x)$s+=$x*($n-$x);return $s;}
    $cost=PHP_INT_MAX;
    foreach($w as $i=>$v){$s=0;foreach($ones as $j=>$x)$s+=(($v>>$j)&1)?$n-$x:$x;if($s<$cost){$best=$i;$cost=$s;}}
    return $best;
}
echo run((int)$argv[1],(int)$argv[2],(int)$argv[3],$W),"\n";
