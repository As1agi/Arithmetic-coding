# Experimental Arithmetic Encoder

This is an experimental arithmetic encoder I built during a weekend sprint to explore compression, probability modelling and information theory.

Yes, AI-assisted development was involved, but I did the research, architectural thinking, experimentation and a good chunk of the implementation myself.

Refference Sources:
https://medium.com/@roselyn.crsstm/arithmetic-coding-854ce46b2e22
https://github.com/WangXuan95/LLMA
https://github.com/WangXuan95/LLMA/blob/main/LLMA.py
https://github.com/saurabhmathur96/gutenberg-stories/blob/master/bookshelf/processed


**This is NOT a production-grade compressor. It's an experimental learning project. Use it at your own risk!**

## Architecture Overview

![Compressor Architecture](Docs/image.png)

## Testing

I tested the encoder using a small text file.

| Metric | Size |
|---|---:|
| Original file | 233 bytes |
| Encoded output | 101 bytes |
| Difference | 132 bytes |

That's approximately a 56.7% reduction in the output size compared with the original file.

I also tested the same input with ZIP, which produced an archive of 272 bytes.

A note on the comparison: this was a tiny test file, so ZIP's archive overhead is significant. The probability model is also external and isn't included in the 101-byte figure. These numbers are an initial experiment, not a general compression benchmark.

## Pros

1. I built it!
2. It actually produces an encoded output.
3. I got to explore arithmetic coding and probability-based compression hands-on.
4. It works on a limited set of inputs. Sometimes. 😂

## Trade-offs and limitations

1. **Fixed vocabulary:** Currently, the encoder cannot handle unknown words. New words need to be added to the training corpus, and the probability model must be regenerated.
2. **No decoder yet:** The encoding side is implemented, but decompression is still unfinished.
3. **Shared model dependency:** The decoder will need access to the same probability model used during encoding.
4. **Lossless reconstruction:** Whitespace preservation and complete byte-for-byte reconstruction still need work.

## What's next?

Maybe I'll revisit this and implement the decoder, improve the probability model and investigate context-based modelling.

For now, this project has served its primary purpose: helping me understand some of the mathematics and engineering behind compression.

More experiments to come!
